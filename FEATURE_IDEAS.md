# Feature Ideas for pwvault

This document outlines potential features and functionalities that could make pwvault more usable and drive adoption, beyond the core planned features (GitHub persistence, CRUD operations, CSV import/export, hybrid encryption with multiple wrappers).

---

## High Priority — Daily Usability

### 1. Clipboard Integration with Auto-Clear

Copy secrets to clipboard with automatic clearing after a timeout.

```bash
pwvault show github --clip        # copy to clipboard, auto-clear after 45s
pwvault show github -c            # short flag
pwvault show github --clip=60     # custom timeout in seconds
```

**Why it matters**: Nobody wants to manually select/copy and worry about clipboard history or forgetting to clear.

---

### 2. Password Generation

Built-in password generator with customizable options.

```bash
pwvault generate                          # default: 20 chars, alphanumeric + symbols
pwvault generate --length 32              # custom length
pwvault generate --no-symbols             # alphanumeric only
pwvault generate --words 5                # passphrase: "correct-horse-battery-staple-xyz"

pwvault insert github --generate          # generate + store in one step
pwvault insert github --generate=32       # generate with custom length
```

**Options to consider**:
- Length
- Character classes (uppercase, lowercase, digits, symbols)
- Exclude ambiguous characters (0/O, 1/l/I)
- Passphrase mode (word-based)

---

### 3. Fuzzy Search / Interactive Selection

When you have hundreds of entries, exact names are painful.

```bash
pwvault show                  # launches fzf-style interactive picker
pwvault show git              # fuzzy matches: github, gitlab, gitea, digital-ocean-git...
pwvault show -i               # force interactive mode
```

**Implementation options**:
- Integrate with fzf if available (`pwvault show | fzf`)
- Built-in fuzzy matching (libraries like `sahilm/fuzzy`)

---

### 4. Shell Completions

Tab completion for secret names in bash/zsh/fish.

```bash
pwvault completion bash > /etc/bash_completion.d/pwvault
pwvault completion zsh > ~/.zfunc/_pwvault
pwvault completion fish > ~/.config/fish/completions/pwvault.fish
```

Cobra (which you're using) has built-in support for this.

---

### 5. Environment Variable Export for Scripts

Inject secrets into environment for scripts and commands.

```bash
# Export to current shell
eval $(pwvault env aws)
# Exports: AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY, AWS_REGION

# Run command with injected environment
pwvault exec aws -- terraform apply
pwvault exec aws -- aws s3 ls

# Custom variable mapping
pwvault exec github --env GITHUB_TOKEN=token -- gh pr list
```

**Metadata format** for env mappings:
```yaml
name: aws
fields:
  access_key: AKIAIOSFODNN7EXAMPLE
  secret_key: wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
  region: us-east-1
env_map:
  access_key: AWS_ACCESS_KEY_ID
  secret_key: AWS_SECRET_ACCESS_KEY
  region: AWS_REGION
```

---

## Medium Priority — Power Features

### 6. TOTP/2FA Support

Store TOTP secrets and generate time-based codes.

```bash
pwvault otp github              # outputs: 482916 (expires in 12s)
pwvault otp github --clip       # copy code to clipboard
pwvault show github --otp       # show password + current OTP

# Storing TOTP secret
pwvault insert github --otp     # prompts for TOTP secret
pwvault insert github --otp-uri "otpauth://totp/GitHub:user?secret=JBSWY3DPEHPK3PXP&issuer=GitHub"
```

**Libraries**: `pquerna/otp` for Go implementation.

---

### 7. Secret Types Beyond Passwords

Support structured secret types, not just password strings.

```bash
pwvault insert --type=card visa
# Prompts for: number, expiry, cvv, cardholder name, billing zip

pwvault insert --type=api stripe
# Prompts for: key, secret, environment (test/live), expiry

pwvault insert --type=ssh personal
# Prompts for: private key, public key, passphrase

pwvault insert --type=note journal
# Opens $EDITOR for freeform secure note

pwvault insert --type=file certificate.pem
# Encrypts and stores arbitrary file
```

**Suggested types**:
- `password` (default)
- `card` (credit/debit card)
- `api` (API key with metadata)
- `ssh` (SSH keypair)
- `note` (secure freeform text)
- `file` (encrypted file attachment)
- `login` (username + password + URL)

---

### 8. Expiry and Rotation Reminders

Track secret expiration and remind users to rotate.

```bash
pwvault insert aws --expires 90d          # expires in 90 days
pwvault insert aws --expires 2025-03-01   # specific date

pwvault expired                           # list all expired secrets
pwvault expiring                          # list secrets expiring within 14 days
pwvault expiring --days 30                # custom window
```

Could integrate with git hooks or cron for notifications.

---

### 9. Audit Log

Track when secrets were accessed or modified.

```bash
pwvault log github                        # access/modification history
pwvault log --all                         # all recent activity
pwvault log --since "2025-01-01"          # filter by date
```

**Storage options**:
- Append-only log file (encrypted)
- Git commit history for modifications (already implicit)
- Separate `.audit` files per secret

---

### 10. Import from Other Password Managers

Lower the barrier to switching.

```bash
pwvault import --from 1password export.1pux
pwvault import --from bitwarden export.json
pwvault import --from lastpass export.csv
pwvault import --from keepass database.kdbx
pwvault import --from pass ~/.password-store
```

**Priority targets** (by market share):
1. Bitwarden (JSON/CSV)
2. 1Password (1pux/CSV)
3. LastPass (CSV)
4. KeePass/KeePassXC (KDBX/CSV)
5. pass (Unix password store) — direct migration path

---

## Lower Priority — Broader Adoption

### 11. Browser Integration

The killer feature for non-CLI users.

**Options (increasing complexity)**:

1. **Browserpass-style**: Separate browser extension that calls pwvault CLI via native messaging
2. **Local HTTP API**: `pwvault serve` runs local server, browser extension communicates via HTTP
3. **Full extension**: More work, but self-contained

**Recommendation**: Support browserpass protocol — it already exists and has extensions for Firefox/Chrome.

---

### 12. Git Sync Command

Make git operations seamless.

```bash
pwvault sync                  # pull, push, handle conflicts
pwvault sync --pull           # just pull
pwvault sync --push           # just push
```

Auto-commit on changes:
```bash
pwvault insert github         # automatically commits "Add github"
pwvault edit github           # automatically commits "Update github"
pwvault rm github             # automatically commits "Remove github"
```

---

### 13. Alternative Sync Backends

Not everyone wants git.

```bash
pwvault init --backend git --remote git@github.com:user/vault.git
pwvault init --backend s3 --bucket my-vault-bucket
pwvault init --backend local                    # no sync, just local
pwvault init --backend folder ~/Dropbox/vault   # manual sync via Dropbox/Syncthing
```

---

### 14. Secret Sharing (Multi-Recipient)

Already planned with your wrapper system, but explicit UX:

```bash
# Add recipient to existing secret
pwvault share github --add alice@example.com    # age public key
pwvault share github --add 0xABCD1234           # GPG key ID

# Create shared secret
pwvault insert team/aws --recipient alice --recipient bob

# List who has access
pwvault recipients github

# Remove access
pwvault share github --remove alice@example.com
```

---

## Quality of Life

### 15. Edit in $EDITOR

```bash
pwvault edit github           # opens decrypted content in $EDITOR, re-encrypts on save
```

Useful for multi-line secrets, notes, or structured data.

---

### 16. Tree View

```bash
pwvault ls                    # flat list
pwvault tree                  # hierarchical view

work/
├── aws
├── github
└── slack
personal/
├── gmail
└── netflix
```

---

### 17. Search Within Secrets

```bash
pwvault grep "api"            # search secret names
pwvault grep --content "prod" # search within decrypted content (slower, security consideration)
```

---

### 18. Templates

Pre-defined templates for common services.

```bash
pwvault insert github --template github
# Prompts for: username, password, 2FA recovery codes, SSH signing key

pwvault templates             # list available templates
pwvault template create myco  # create custom template
```

---

## Summary: Recommended Implementation Order

### Phase 1 — Make it Usable Daily
1. Clipboard with auto-clear (`--clip`)
2. Password generation (`generate`, `--generate`)
3. Shell completions
4. Edit in `$EDITOR`
5. Tree view / better listing

### Phase 2 — Power User Features
6. Fuzzy search / fzf integration
7. Environment export (`env`, `exec`)
8. TOTP support
9. Import from Bitwarden/1Password/LastPass

### Phase 3 — Broader Adoption
10. Structured secret types
11. Expiry tracking
12. Browser integration
13. Git sync helpers
14. Multi-recipient sharing UX

---

## Competitive Landscape

| Feature | pass | gopass | Bitwarden CLI | pwvault |
|---------|------|--------|---------------|---------|
| Clipboard | ✓ | ✓ | ✓ | planned |
| TOTP | plugin | ✓ | ✓ | planned |
| Browser | browserpass | gopass | native | planned |
| Generate | ✓ | ✓ | ✓ | planned |
| Git sync | ✓ | ✓ | ✗ | planned |
| Multi-key | ✓ | ✓ | ✗ | planned |
| Fuzzy | via fzf | built-in | ✗ | planned |

**Differentiation opportunities**:
- Hybrid encryption (GPG + age + passphrase)
- Better structured secret types
- Modern UX with good defaults
- Easy migration from other tools
