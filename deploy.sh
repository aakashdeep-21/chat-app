#!/bin/bash
set -e

echo "========================================="
echo "  Chat App - EC2 Deployment Script"
echo "========================================="

# This script runs ON the EC2 instance after SSH-ing in.
# Prerequisites: Ubuntu 22.04/24.04 AMI on t2.micro

# --- Step 1: Install Docker & Docker Compose ---
echo "[1/5] Installing Docker..."

if ! command -v docker &> /dev/null; then
    sudo apt-get update -y
    sudo apt-get install -y ca-certificates curl gnupg
    sudo install -m 0755 -d /etc/apt/keyrings
    curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg
    sudo chmod a+r /etc/apt/keyrings/docker.gpg

    echo \
      "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
      $(. /etc/os-release && echo "$VERSION_CODENAME") stable" | \
      sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

    sudo apt-get update -y
    sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

    sudo usermod -aG docker $USER
    echo "Docker installed. You may need to log out and back in for group changes."
else
    echo "Docker already installed."
fi

# --- Step 2: Clone or update the repo ---
echo "[2/5] Setting up project..."

APP_DIR=~/chat-app

if [ -d "$APP_DIR" ]; then
    echo "Updating existing repo..."
    cd "$APP_DIR"
    git pull
else
    echo "Clone the repo manually first:"
    echo "  git clone <your-repo-url> ~/chat-app"
    echo "Then re-run this script."
    exit 1
fi

# --- Step 3: Set up environment ---
echo "[3/5] Checking environment..."

if [ ! -f "$APP_DIR/.env.production" ]; then
    echo "ERROR: .env.production not found!"
    echo "Create it with:"
    echo "  DB_USER=postgres"
    echo "  DB_PASSWORD=<strong-password>"
    echo "  DB_NAME=chatapp"
    exit 1
fi

if [ ! -f "$APP_DIR/backend/config/firebase-service-account.json" ]; then
    echo "ERROR: Firebase service account key not found!"
    echo "Copy it to: $APP_DIR/backend/config/firebase-service-account.json"
    exit 1
fi

# --- Step 4: Build and start ---
echo "[4/5] Building and starting services..."

cd "$APP_DIR"
sudo docker compose -f docker-compose.prod.yml --env-file .env.production up -d --build

# --- Step 5: Verify ---
echo "[5/5] Verifying deployment..."

sleep 10

if curl -sf http://localhost/health > /dev/null; then
    echo ""
    echo "========================================="
    echo "  Deployment successful!"
    echo "  Health check: OK"
    echo ""
    PUBLIC_IP=$(curl -sf http://169.254.169.254/latest/meta-data/public-ipv4 || echo "<your-ec2-public-ip>")
    echo "  Your app is live at: http://$PUBLIC_IP"
    echo "========================================="
else
    echo ""
    echo "Health check failed. Check logs with:"
    echo "  sudo docker compose -f docker-compose.prod.yml logs"
fi
