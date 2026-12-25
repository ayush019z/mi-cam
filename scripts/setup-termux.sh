#!/data/data/com.termux/files/usr/bin/bash
# One-command MiCam installer for Android Termux (uses Alpine proot-distro)
set -e

echo "==> Updating Termux and installing dependencies..."
pkg update -y && pkg install -y proot-distro curl termux-tools

if ! proot-distro list --installed 2>/dev/null | grep -q "alpine"; then
  echo "==> Installing Alpine Linux..."
  proot-distro install alpine
fi

echo "==> Installing ffmpeg + ca-certificates inside Alpine..."
proot-distro login alpine -- sh -c "apk update && apk add --no-cache ca-certificates ffmpeg curl"

echo "==> Creating launcher at ~/start-micam.sh..."
cat > "$HOME/start-micam.sh" << 'EOF'
#!/data/data/com.termux/files/usr/bin/bash
termux-wake-lock 2>/dev/null || true
if [ ! -f "$HOME/micam" ]; then
  echo "Place the micam-linux-arm64 binary at $HOME/micam (download from GitHub Actions artifacts)."
  exit 1
fi
chmod +x "$HOME/micam"
proot-distro login alpine -- sh -c "cd /data/data/com.termux/files/home && ./micam"
EOF
chmod +x "$HOME/start-micam.sh"

echo ""
echo "Done! Next:"
echo "  1. Download micam-linux-arm64 from GitHub Actions and place it at ~/micam"
echo "  2. Run: ~/start-micam.sh"
echo "  3. Open: http://127.0.0.1:1984"
