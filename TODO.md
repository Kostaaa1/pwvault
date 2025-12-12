---

1. Race condition in WrapAll (metadata.go)
2. Zero-out DEK from memory? used bvefore writing
3. Implement passphrase DEK encryption
4. Path traversal vulnerability
5. Write package for batch atomic file writes (who gives a fuck)
6. Learn about file permissions - use 0600 for sensitive daya (.enc) - do file modes matter even if i use pwvaults with .git
7. Fix error handling
8. Add context timeout for DEK encryptors
9. Refactor buildMetadata function

DirectoryLevel (Policy/Config)

  type DirectoryLevel struct {
      // Access Control
      Recipients map[backendType][]Recipient `json:"recipients"`
      Mode       string                      `json:"mode"` // "extend" | 
  "replace"

      // Encryption Preferences
      DefaultBackend   backendType   `json:"default_backend"`    // Prefer gpg, 
  age, or passphrase
      RequiredBackends []backendType `json:"required_backends"`  // Must encrypt 
  with these

      // Password Generation Policy
      PasswordPolicy *PasswordPolicy `json:"password_policy,omitempty"`

      // Rotation & Expiration
      MaxAge         *time.Duration `json:"max_age,omitempty"`          // Force 
  rotation after N days
      RotationPolicy *RotationPolicy `json:"rotation_policy,omitempty"`

      // Audit & Compliance
      AuditRequired bool     `json:"audit_required"`      // Log all access
      Compliance    []string `json:"compliance,omitempty"` // ["SOC2", "HIPAA", 
  "PCI-DSS"]

      // Git Integration
      AutoCommit  bool   `json:"auto_commit"`           // Auto-commit changes
      GitRemote   string `json:"git_remote,omitempty"`  // Push to this remote
      RequireSign bool   `json:"require_sign"`          // Require GPG-signed 
  commits

      // Notifications
      NotifyOnAccess []string `json:"notify_on_access,omitempty"` // Email/Slack 
  on decrypt

      // Metadata
      Description string    `json:"description,omitempty"`
      Owner       string    `json:"owner,omitempty"`  // Team/person responsible
      CreatedAt   time.Time `json:"created_at"`
      UpdatedAt   time.Time `json:"updated_at"`
  }

  type PasswordPolicy struct {
      MinLength      int    `json:"min_length"`
      RequireUpper   bool   `json:"require_upper"`
      RequireLower   bool   `json:"require_lower"`
      RequireDigits  bool   `json:"require_digits"`
      RequireSymbols bool   `json:"require_symbols"`
      DisallowReuse  int    `json:"disallow_reuse"` // Can't reuse last N 
  passwords
      CheckPwned     bool   `json:"check_pwned"`    // Check haveibeenpwned
  }

  type RotationPolicy struct {
      Interval    time.Duration `json:"interval"`     // Rotate every 90 days
      WarnBefore  time.Duration `json:"warn_before"`  // Warn 7 days before 
  expiry
      AutoRotate  bool          `json:"auto_rotate"`  // Auto-generate new 
  password
  }

  SealedEntry Metadata

  type SealedEntry struct {
      // Core encryption data
      Version     uint64                     `json:"version"`
      Name        string                     `json:"name"`
      Nonce       []byte                     `json:"nonce"`
      CipherText  []byte                     `json:"cipher_text"`
      WrappedKeys map[backendType]WrappedKey `json:"wrapped_keys"`

      // Entry metadata
      Metadata EntryMetadata `json:"metadata"`
  }

  type EntryMetadata struct {
      // Organization
      Tags        []string          `json:"tags,omitempty"`        // 
  ["production", "critical"]
      Category    string            `json:"category,omitempty"`    // "api-key", 
  "database", "service"
      Description string            `json:"description,omitempty"`
      URL         string            `json:"url,omitempty"`         // Associated 
  website

      // Security
      Strength       int       `json:"strength,omitempty"`        // 0-100 
  password strength
      IsPwned        bool      `json:"is_pwned"`                  // Found in 
  breach database
      LastPwnedCheck time.Time `json:"last_pwned_check,omitempty"`

      // Lifecycle
      ExpiresAt      *time.Time `json:"expires_at,omitempty"`    // Password 
  expires
      RotateAfter    *time.Time `json:"rotate_after,omitempty"`  // Suggest 
  rotation
      LastRotated    *time.Time `json:"last_rotated,omitempty"`

      // Access tracking
      LastAccessed   *time.Time `json:"last_accessed,omitempty"`
      AccessCount    int        `json:"access_count"`
      LastAccessedBy string     `json:"last_accessed_by,omitempty"` // User who 
  decrypted

      // Relationships
      RelatedEntries []string          `json:"related_entries,omitempty"` // 
  Linked passwords
      ParentEntry    string            `json:"parent_entry,omitempty"`    // If 
  this is derived

      // Custom fields (encrypted)
      CustomFields   map[string][]byte `json:"custom_fields,omitempty"`   // 
  Extra encrypted data

      // History
      PreviousVersions []string   `json:"previous_versions,omitempty"` // 
  References to old versions

      // Audit
      CreatedBy  string    `json:"created_by,omitempty"`
      UpdatedBy  string    `json:"updated_by,omitempty"`
      CreatedAt  time.Time `json:"created_at"`
      UpdatedAt  time.Time `json:"updated_at"`
  }

  ---
  Real-World Examples

  Example 1: Production directory with strict policy

  # .pwvault/Production/config.yaml
  recipients:
    gpg:
      - id: admin@company.com
        created_at: 2025-01-01T00:00:00Z
  mode: replace  # Only admins, ignore parent config

  # Enforce strong passwords
  password_policy:
    min_length: 32
    require_symbols: true
    check_pwned: true
    disallow_reuse: 5

  # Force rotation
  max_age: 2160h  # 90 days
  rotation_policy:
    interval: 2160h
    warn_before: 168h  # 7 days
    auto_rotate: false

  # Compliance
  audit_required: true
  compliance: ["SOC2", "PCI-DSS"]
  notify_on_access:
    - security@company.com

  # Git settings
  auto_commit: true
  require_sign: true

  owner: "Security Team"
  description: "Production credentials - restricted access"

  Example 2: Entry with rich metadata

  # Production/aws-root.yaml
  version: 3
  name: Production/aws-root
  nonce: [...]
  cipher_text: [...]
  wrapped_keys:
    gpg:
      cipher_key: [...]
      recipients: [...]

  metadata:
    tags: ["aws", "root", "critical", "production"]
    category: "cloud-provider"
    description: "AWS root account password"
    url: "https://console.aws.amazon.com"

    strength: 98
    is_pwned: false
    last_pwned_check: 2025-12-12T10:00:00Z

    expires_at: 2026-03-15T00:00:00Z
    last_rotated: 2025-12-15T00:00:00Z
    rotate_after: 2026-03-01T00:00:00Z

    last_accessed: 2025-12-11T15:30:00Z
    access_count: 47
    last_accessed_by: "alice@company.com"

    related_entries:
      - "Production/aws-mfa-device"
      - "Production/aws-billing-alerts"

    custom_fields:
      account_id: [encrypted]
      mfa_serial: [encrypted]
      recovery_email: [encrypted]

    previous_versions:
      - ".pwvault/history/aws-root.v2.yaml"
      - ".pwvault/history/aws-root.v1.yaml"

    created_by: "devops@company.com"
    updated_by: "alice@company.com"
    created_at: 2024-01-01T00:00:00Z
    updated_at: 2025-12-15T00:00:00Z

  ---
  What's Actually Important?

  Start with (MVP):

  // DirectoryLevel - minimal
  type DirectoryLevel struct {
      Recipients map[backendType][]Recipient
      Mode       string
      CreatedAt  time.Time
      UpdatedAt  time.Time
  }

  // EntryMetadata - minimal
  type EntryMetadata struct {
      Tags       []string
      ExpiresAt  *time.Time
      CreatedAt  time.Time
      UpdatedAt  time.Time
  }

  Add later (as needed):

  - Password policies - if generating passwords
  - Rotation policies - if enforcing rotation
  - Audit logging - if compliance required
  - Access tracking - if you want analytics
  - Custom fields - if storing more than just password

  ---
  Recommendation

  Phase 1 (Now):
  type DirectoryLevel struct {
      Recipients     map[backendType][]Recipient `json:"recipients"`
      Mode           string                      `json:"mode"`
      DefaultBackend backendType
  `json:"default_backend,omitempty"`
      CreatedAt      time.Time                   `json:"created_at"`
      UpdatedAt      time.Time                   `json:"updated_at"`
  }

  type EntryMetadata struct {
      Tags      []string   `json:"tags,omitempty"`
      ExpiresAt *time.Time `json:"expires_at,omitempty"`
      CreatedAt time.Time  `json:"created_at"`
      UpdatedAt time.Time  `json:"updated_at"`
  }

  Phase 2 (Later):
  - Add PasswordPolicy
  - Add RotationPolicy
  - Add access tracking (LastAccessed, AccessCount)

  Phase 3 (Advanced):
  - Add audit logging
  - Add compliance features
  - Add custom fields

  Does this help? Which features are you most interested in?