#!/bin/bash

echo "Building Nova..."
go build -o nova main.go

if [ $? -ne 0 ]; then
    echo "Build failed. Please ensure you have Go installed."
    exit 1
fi

echo "Moving Nova to /usr/local/bin/ (you may be prompted for your sudo password)..."
sudo mv nova /usr/local/bin/

if [ $? -eq 0 ]; then
    echo "Nova installed successfully!"
    echo "Verify by running: which nova"
else
    echo "Installation failed."
fi
