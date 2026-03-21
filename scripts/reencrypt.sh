#!/bin/bash
# Re-encrypt WireGuard config from GPG public key to symmetric AES256 with PIN
set -e

read -s -p "YubiKey PIN: " PIN
echo

echo "Killing gpg-agent..."
gpgconf --kill gpg-agent 2>/dev/null || true
sleep 1

echo "Decrypting current config..."
ykman piv objects export 5f0001 - \
  | gpg --batch --pinentry-mode loopback --passphrase "" --decrypt --no-auto-check-trustdb 2>/dev/null \
  > /tmp/wg-plain.conf

echo "Re-encrypting with symmetric AES256..."
gpgconf --kill gpg-agent 2>/dev/null || true
gpg --batch --yes --pinentry-mode loopback --passphrase "$PIN" \
  --symmetric --cipher-algo AES256 \
  /tmp/wg-plain.conf 2>/dev/null

echo "Writing back to YubiKey slot 5f0001..."
ykman piv objects import 5f0001 /tmp/wg-plain.conf.gpg -P "$PIN"

echo "Cleaning up..."
rm -f /tmp/wg-plain.conf /tmp/wg-plain.conf.gpg
unset PIN

echo "Done! Config is now encrypted with your PIN."
