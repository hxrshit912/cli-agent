package bot

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/go-github/v62/github"
	"golang.org/x/oauth2"

	"nova/internal/agent"
	"nova/internal/logger"
)

// GitHubBot manages the webhook server and GitHub API client.
type GitHubBot struct {
	client        *github.Client
	agent         *agent.Agent
	webhookSecret string
	botUsername   string // The username of the bot to look for mentions
	log           *logger.Logger
}

// NewGitHubBot initializes a new GitHubBot.
func NewGitHubBot(token, webhookSecret, botUsername string, novaAgent *agent.Agent) *GitHubBot {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	return &GitHubBot{
		client:        client,
		agent:         novaAgent,
		webhookSecret: webhookSecret,
		botUsername:   botUsername,
		log:           logger.NewLogger(),
	}
}

// Start listens for incoming webhooks on the specified port.
func (b *GitHubBot) Start(port int) error {
	http.HandleFunc("/webhook", b.handleWebhook)
	addr := fmt.Sprintf(":%d", port)
	b.log.Info("Starting GitHub Webhook server on %s", addr)
	return http.ListenAndServe(addr, nil)
}

func (b *GitHubBot) handleWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := github.ValidatePayload(r, []byte(b.webhookSecret))
	if err != nil {
		b.log.Error("Failed to validate payload: %v", err)
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}

	event, err := github.ParseWebHook(github.WebHookType(r), payload)
	if err != nil {
		b.log.Error("Failed to parse webhook: %v", err)
		http.Error(w, "Failed to parse", http.StatusBadRequest)
		return
	}

	switch e := event.(type) {
	case *github.IssueCommentEvent:
		if *e.Action == "created" {
			b.handleIssueComment(e)
		}
	default:
		// Ignore other events
	}

	w.WriteHeader(http.StatusOK)
}

func (b *GitHubBot) handleIssueComment(event *github.IssueCommentEvent) {
	comment := event.GetComment().GetBody()
	
	// Check if the bot is mentioned
	mentionPrefix := fmt.Sprintf("@%s", b.botUsername)
	if b.botUsername != "" && !strings.Contains(comment, mentionPrefix) {
		return
	}

	b.log.Info("Received command from %s on issue #%d", event.GetSender().GetLogin(), event.GetIssue().GetNumber())

	// Strip the mention prefix from the prompt
	prompt := strings.TrimSpace(strings.ReplaceAll(comment, mentionPrefix, ""))
	if prompt == "" {
		return
	}

	ctx := context.Background()
	
	// Post a reaction (e.g., eyes) to indicate it's working
	owner := event.GetRepo().GetOwner().GetLogin()
	repo := event.GetRepo().GetName()
	issueNum := event.GetIssue().GetNumber()
	commentID := event.GetComment().GetID()
	
	_, _, _ = b.client.Reactions.CreateIssueCommentReaction(ctx, owner, repo, commentID, "eyes")

	// Run the agent
	answer, err := b.agent.Run(ctx, prompt)
	if err != nil {
		b.log.Error("Agent run failed: %v", err)
		answer = fmt.Sprintf("❌ Error: %v", err)
	}

	if answer != "" {
		// Post the answer back as a comment
		issueComment := &github.IssueComment{Body: github.String(answer)}
		_, _, err = b.client.Issues.CreateComment(ctx, owner, repo, issueNum, issueComment)
		if err != nil {
			b.log.Error("Failed to post comment: %v", err)
		}
	}
}
