# Feature Map

> Auto-maintained index of every user-facing feature and the code path that implements it. Updated alongside the code — not after the fact.

## Login & Authentication

User authentication via username/password, creating session tokens for subsequent API/UI requests.

**Flow:**

1. `src/presentation/api/controller/authentication.go` — POST /api/v1/auth/login receives credentials
2. `src/presentation/ui/presenter/login/` — UI login form submission
3. `src/domain/useCase/createSessionToken.go` — Validates credentials and generates JWT token
4. `src/infra/auth/` — Token creation and signing
5. `src/infra/internalDatabase/` — Persists and retrieves account credentials

---

## Account Management

Create, read, update, and delete user accounts. Create and manage secure access public keys for API authentication.

**Flow:**

1. `src/presentation/api/controller/account.go` — Account REST endpoints (GET, POST, PUT, DELETE)
2. `src/presentation/cli/controller/account.go` — CLI account commands
3. `src/presentation/ui/presenter/accounts/` — Web dashboard account management pages
4. `src/domain/useCase/createAccount.go` — Account creation logic with validation
5. `src/domain/useCase/updateAccount.go` — Account update operations
6. `src/domain/useCase/deleteAccount.go` — Account deletion with cleanup
7. `src/domain/useCase/createSecureAccessPublicKey.go` — Generate API keys
8. `src/infra/account/` — Account repository implementation
9. `src/infra/internalDatabase/` — Persistent storage of accounts and keys

---

## Database Management

Create, configure, and delete relational databases (PostgreSQL, MySQL, MariaDB). Manage database users and their credentials.

**Flow:**

1. `src/presentation/api/controller/database.go` — Database REST endpoints (GET, POST, DELETE)
2. `src/presentation/cli/controller/database.go` — CLI database commands
3. `src/presentation/ui/presenter/databases/` — Web dashboard database management UI
4. `src/domain/useCase/createDatabase.go` — Database creation orchestration
5. `src/domain/useCase/deleteDatabase.go` — Database deletion and cleanup
6. `src/domain/useCase/createDatabaseUser.go` — Add user to database
7. `src/domain/useCase/deleteDatabaseUser.go` — Remove user from database
8. `src/infra/database/` — Multi-engine database service implementations
9. `src/infra/internalDatabase/` — Metadata persistence

---

## Service Deployment (Marketplace)

Browse and install applications and services from the marketplace catalog. One-click deployments with configurable parameters.

**Flow:**

1. `src/presentation/api/controller/marketplace.go` — Marketplace REST endpoints
2. `src/presentation/cli/controller/marketplace.go` — CLI marketplace commands
3. `src/presentation/ui/presenter/marketplace/` — Web dashboard marketplace UI
4. `src/domain/useCase/createInstallableService.go` — Marketplace app installation
5. `src/domain/useCase/createCustomService.go` — Custom service creation
6. `src/infra/marketplace/` — Marketplace catalog and installation orchestration
7. `src/infra/services/` — Service lifecycle management
8. `src/infra/internalDatabase/` — Service metadata and installation history

---

## Application Mappings

Configure domain/path mappings to route traffic to deployed applications. Secure mappings with rate limits, bandwidth caps, and connection limits.

**Flow:**

1. `src/presentation/api/controller/virtualHost.go` — Mapping REST endpoints
2. `src/presentation/cli/controller/virtualHost.go` — CLI mapping commands
3. `src/presentation/ui/presenter/mappings/` — Web dashboard mapping configuration UI
4. `src/domain/useCase/createMapping.go` — Mapping creation and routing setup
5. `src/domain/useCase/createMappingSecurityRule.go` — Add rate/bandwidth/connection limits
6. `src/infra/vhost/` — NGINX virtual host configuration generation
7. `src/infra/internalSetup/` — Web server reload after config changes
8. `src/infra/internalDatabase/` — Mapping metadata persistence

---

## Scheduled Tasks (Cron)

Create, configure, and execute scheduled background tasks on a recurring schedule.

**Flow:**

1. `src/presentation/api/controller/cron.go` — Cron REST endpoints (GET, POST, PUT, DELETE)
2. `src/presentation/cli/controller/cron.go` — CLI cron commands
3. `src/presentation/ui/presenter/crons/` — Web dashboard cron management UI
4. `src/domain/useCase/createCron.go` — Cron job creation with schedule validation
5. `src/domain/useCase/updateCron.go` — Cron modification
6. `src/domain/useCase/deleteCron.go` — Cron deletion
7. `src/infra/cron/` — Cron repository implementation
8. `src/infra/scheduledTask/` — Task scheduler and execution engine
9. `src/infra/internalDatabase/` — Cron schedule and execution log persistence

---

## SSL/TLS Certificates

Manage SSL certificates including Let's Encrypt integration for automated HTTPS. Support both self-signed and publicly trusted certificates.

**Flow:**

1. `src/presentation/api/controller/ssl.go` — SSL REST endpoints
2. `src/presentation/cli/controller/ssl.go` — CLI SSL commands
3. `src/presentation/ui/presenter/ssls/` — Web dashboard SSL management UI
4. `src/domain/useCase/createPubliclyTrustedSslPair.go` — Let's Encrypt certificate provisioning
5. `src/infra/ssl/` — SSL certificate management and renewal
6. `src/infra/helper/` — Certificate generation utilities (self-signed)
7. `src/presentation/http.go` — HTTPS server setup with certificates
8. `src/infra/internalDatabase/` — Certificate metadata and tracking

---

## File Manager

Browse, upload, download, delete, and compress files within the container filesystem.

**Flow:**

1. `src/presentation/api/controller/files.go` — File REST endpoints (GET, POST, DELETE)
2. `src/presentation/cli/controller/files.go` — CLI file commands
3. `src/presentation/ui/presenter/fileManager/` — Web dashboard file browser UI
4. `src/domain/useCase/copyUnixFile.go` — File copy operation
5. `src/domain/useCase/compressUnixFiles.go` — Archive creation
6. `src/domain/useCase/deleteUnixFile.go` — File deletion
7. `src/infra/files/` — File repository implementation
8. `src/infra/helper/` — Filesystem utilities and path validation

---

## Runtime Management

Configure programming language runtimes (PHP, Node.js, Python) including version selection and environment variables. PHP version and settings changes are synchronous; valid PHP module changes requested through the API are scheduled, while malformed module entries are reported immediately.

**Flow:**

1. `src/presentation/api/controller/runtime.go` — Runtime REST endpoints
2. `src/presentation/cli/controller/runtime.go` — Runtime CLI commands
3. `src/presentation/ui/presenter/runtimes/` — Web dashboard runtime configuration UI; distinguishes an unmapped virtual host from a failed config read and reports the latter
4. `src/domain/useCase/createInstallableService.go` — Runtime installation as a service
5. `src/domain/useCase/updatePhpVersion.go` — Validates the selected version and applies the version change synchronously
6. `src/domain/useCase/updatePhpSettings.go` — Applies PHP settings synchronously
7. `src/domain/useCase/updatePhpModules.go` — Validates the current PHP version and supported modules, discards duplicates, and returns per-module update results
8. `src/domain/valueObject/phpModuleName.go` — Validates PHP module name syntax
9. `src/infra/runtime/` — Runtime environment setup and version management; reads PHP module compatibility from the installed service assets, applies all module changes, restarts once, and verifies final module states; every runtime conf write — settings, version, hostname, and virtual host creation — goes through the tk file clerk, which replaces matches atomically; every restart validates the web server config first
10. `src/presentation/liaison/runtime.go` — Orchestrates version/settings updates and creates a scheduled task for API module changes
11. `src/presentation/cli/controller/runtime.go` — Exposes the synchronous `runtime php update-modules` worker command
12. `src/presentation/ui/presenter/runtimes/phpState.js` — Diffs the edited module statuses against the page snapshot and submits only changes; the scheduled tasks popover reports task outcomes
13. `services/runtime/php-webserver/assets/modules.yaml` — Development checkout of the PHP version/module compatibility catalog
14. `src/infra/services/` — Service lifecycle (start/stop runtimes)
15. `src/infra/internalSetup/webServerSetup.go` — On boot, sets the LSPHP child process and connection capacity from the container memory (five per GiB, with a one-GiB floor, capped at three hundred) and the web server worker count from the container CPU count (one per four cores, capped at sixteen)
16. `src/infra/internalDatabase/` — Runtime configuration persistence

---

## System Overview & Monitoring

Display system health, hardware specs, uptime, IP address, and operational metrics. Quick access to common actions.

**Flow:**

1. `src/presentation/api/controller/o11y.go` — System metrics REST endpoint
2. `src/presentation/ui/presenter/overview/` — Web dashboard system overview page; paired cards around a full-width services table, with the terminal sessions, marketplace and services data tables
3. `src/infra/o11y/` — System observability and metrics collection
4. `src/infra/internalDatabase/` — Historical metric storage

---

## Initial Setup Wizard

One-time setup flow to create the first admin account and configure system defaults.

**Flow:**

1. `src/presentation/api/controller/setup.go` — Setup REST endpoints (gated on account count)
2. `src/presentation/ui/presenter/setup/` — Web dashboard multi-step setup form
3. `src/domain/useCase/createFirstAccount.go` — Initial admin account creation
4. `src/infra/internalSetup/` — Initial web server configuration
5. `src/infra/internalDatabase/` — First account persistence

---

## Virtual Host Configuration

Automatically generate and manage NGINX configuration for hosting multiple applications and mappings.

**Flow:**

1. `src/infra/vhost/` — Virtual host configuration generator and manager
2. `src/infra/internalSetup/primaryVirtualHostSynchronizer.go` — Detects `PRIMARY_VHOST` env changes and triggers sync
3. `src/infra/internalSetup/` — Web server reload and NGINX integration
4. `src/infra/internalSetup/primaryVirtualHostSynchronizer.go:dbUpdater` — Atomically updates the primary vhost row and bulk-migrates matching mappings hostnames in one GORM transaction
5. `src/infra/runtime/runtimeCmdRepo.go:UpdatePhpVirtualHostHostname` — Primary PHP vhost hostname rename via in-place sed substitution (preserves user php_ini customizations); restarts `php-webserver`
6. `src/presentation/api/controller/virtualHost.go` — API endpoints for vhost management
7. `src/infra/internalDatabase/` — Vhost configuration metadata

---

## Activity Auditing

Log all user actions, system events, and administrative operations for compliance and debugging.

**Flow:**

1. `github.com/goinfinite/tk/src/infra/activityRecord/` — Activity record query and command repositories
2. `src/presentation/api/middleware/` — Request logging middleware captures API calls
3. `src/presentation/ui/middleware/` — Request logging middleware captures UI actions
4. `src/presentation/cli/middleware/` — Command execution logging
5. `github.com/goinfinite/tk/src/infra/db/` — Trail database stores complete audit history

---

## Service Lifecycle Management

Deploy, configure, start, stop, and remove user applications and system services.

**Flow:**

1. `src/presentation/api/controller/marketplace.go` — Service installation endpoints
2. `src/presentation/api/controller/services.go` — Service lifecycle endpoints
3. `src/presentation/cli/controller/services.go` — CLI service commands
4. `src/domain/useCase/createInstallableService.go` — Service installation orchestration
5. `src/domain/useCase/deleteService.go` — Service removal
6. `src/infra/services/` — Service deployment, configuration, and lifecycle
7. `src/infra/database/` — Database service management (PostgreSQL, MySQL, etc.)
8. `src/infra/runtime/` — Runtime service management
9. `src/infra/internalDatabase/` — Service metadata and configuration

---

## Request Authentication & Authorization

Verify user identity and permissions for all API and UI requests via JWT tokens or session cookies.

**Flow:**

1. `src/presentation/api/middleware/` — API Bearer token and API key verification
2. `src/presentation/ui/middleware/` — UI session cookie verification
3. `src/infra/auth/` — JWT token validation
4. `src/infra/internalDatabase/` — Account lookup and permission verification
5. `src/domain/useCase/createSessionToken.go` — Token generation on login

---

## Scheduled Task Execution

Execute background tasks at configured schedules, logging execution history and results. The dashboard raises a banner when a tracked task reaches the completed state, because the page data is probably outdated. The banner watches the five newest tasks only. A task that leaves that window completes without raising the banner. This is an accepted limitation.

**Flow:**

1. `src/infra/scheduledTask/` — Task scheduler and execution engine
2. `src/infra/cron/` — Cron job repository
3. `src/presentation/api/controller/scheduledTask.go` — Task execution tracking REST endpoint
4. `src/presentation/ui/presenter/footer/footer.go` — Footer presenter reads the newest tasks and renders them with the status snapshot
5. `src/presentation/ui/layout/footer/footer.templ` — Footer fragment embeds the task status snapshot and reports it to the Alpine store on every refresh
6. `src/presentation/ui/layout/main/state.js` — Compares each snapshot with the previous one and raises the completion banner on a transition to completed
7. `src/presentation/ui/layout/main/main.templ` — Renders the completion banner with the page content refresh action
8. `src/infra/internalDatabase/` — Task schedule and execution log persistence

---

## Secure API Key Management

Create, revoke, and manage API keys for secure programmatic access to the system.

**Flow:**

1. `src/presentation/api/controller/account.go` — API key management endpoints
2. `src/domain/useCase/createSecureAccessPublicKey.go` — Key generation
3. `src/infra/auth/` — Key validation middleware
4. `src/infra/internalDatabase/` — API key storage and retrieval

---

## Web Terminal

Open persistent terminal sessions. By default a session runs as `nobody`, the same user that owns the web files, so the account can manage `/app` and its sites. The custom create form can run the session as the account's own Linux user instead, with the account home as the working directory. tmux holds every session, so it survives a browser close and an os-api restart. The dashboard, the REST API and the CLI expose the same resource. A session carries an optional display name stored in the tmux user option `@os-name`, so the name dies with the session. Sessions get `$HOME/.local/bin` on PATH and `COLORTERM=truecolor`, and tmux advertises RGB to the browser, so installed tools and truecolor TUIs work.

**Flow:**

1. `src/presentation/api/controller/terminalSession.go` — terminal session REST endpoints and the WebSocket attach
2. `src/presentation/cli/controller/terminal.go` — CLI `terminal` commands, including `rename`, `--run-as-username` and an `su`-based interactive attach
3. `src/presentation/ui/presenter/terminal/` — the sessions modal fragment with the vertical session rail, the new-session button with its gear button for the custom create form, the run-as selector and the xterm.js client
4. `src/presentation/ui/presenter/overview/` — terminal sessions data table with per-row attach, rename and kill, and a new-session button that creates a session with the defaults
5. `src/presentation/ui/layout/main/main.templ` — layout-level terminal sessions modal
6. `src/presentation/liaison/terminalSession.go` — untrusted input to DTOs and the attach handle
7. `src/domain/useCase/createTerminalSession.go` — owner resolution, run-as validation, the working-dir default and the thirty-session per-account cap
8. `src/domain/useCase/readTerminalSessions.go` — operator-scoped read; super-admins enumerate accounts
9. `src/domain/useCase/updateTerminalSession.go` — authorized rename
10. `src/domain/useCase/deleteTerminalSession.go` — authorized delete
11. `src/infra/terminalSession/` — tmux client and PTY attach; each identity gets its own credential, environment and socket, and the query repo merges the owner's and the nobody lists
12. `Containerfile` — tmux package, the root-owned `/app` with the group-writable sticky bit, the shared mise toolchain dir, the `$HOME/.local/bin` PATH entry and the tmux RGB config

---

## Responsive Web Dashboard

Serve embedded static assets (CSS, JavaScript, images) for the web UI with responsive design.

**Flow:**

1. `src/presentation/ui/` — UI initialization and routing
2. `src/presentation/ui/router.go` — Route registration for all pages
3. `src/presentation/ui/assets/` — Embedded static files (Tailwind CSS, JS)
4. `src/presentation/ui/layout/` — Page layout templates
5. `src/presentation/ui/component/` — Reusable UI components
6. `src/presentation/ui/presenter/` — Page-specific presenters
7. `src/presentation/ui/middleware/` — Asset serving and authentication
8. `src/infra/internalDatabase/` — Page data queries

</context>
