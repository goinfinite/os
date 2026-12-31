# Changelog

```log
0.4.0 - 2026/12/24
feat(envs): default IP header and trail database path
refactor: upgrade go, tk/ui, trail DB indexes and static swagger
fix(http): set read header timeout
docs(api): document body-based database user route
test(ui): cover static swagger specs and database user route
docs: update guides for the upgrade
chore: bump version to 0.4.0
fix(container): keep nginx upgraded and rotate logs
fix(runtime): repair php aliases and error reporting
fix(services): delete services missing from supervisor
fix(terminal): inherit allowlisted container environment
fix(ui): explain super admin privileges
chore(deps): bump goinfinite/ui to v0.4.2
docs: document read-path IP policy
chore: update local tooling configuration
fix(vhost): return validation errors after rollback
fix(ui): move table JSONScript elements into cells
feat(ui): support more file editor formats
feat(files): move multiple files into a directory
feat(ui): refine file manager layout and controls
fix(ui): align super admin privilege hint
feat(dev): allow configuring dev bind address
chore(deps): bump goinfinite/ui to v0.4.3
refactor(ui): migrate file manager controls to goinfinite/ui

0.3.5 - 2026/09/17
feat(terminal): add persistent terminal sessions backed by tmux
feat(terminal): expose sessions in the REST API with pagination and a websocket attach
feat(terminal): add the terminal page, layout modal and footer trigger
feat(cli): add the terminal create, list, delete and attach commands
feat(ui): add the card component and reorganize the overview grid
test(terminal): add the CLI lifecycle and browser suites
chore: bake tmux into the container image
refactor: drop the FailedTo error message prefix
chore: adopt biome for JavaScript lint and formatting
chore: bump version to 0.3.5
chore: bump xterm to 6.0.0
chore: add zed project settings
chore: pin biome and float dev tools in mise
refactor: use slog and the Read naming convention
refactor: declare errors before the nil check
fix(runtime): resolve php module ini files by priority prefix
test(runtime): cover the php module enable and disable lifecycle
chore: exclude the test suite from the build context and air watch
chore(deps): bump tk, ui and echo
feat(terminal): rename sessions
refactor(ui): take buttons and dialogs from goinfinite/ui
fix(ui): list the primary virtual host first in install forms
refactor(pagination): keep the page defaults in the use case
refactor(ui): render the overview data tables from goinfinite/ui
fix(account): keep sudo membership and chown the ssh directory
fix(container): set the sticky bit on /app
docs(ui): correct the card wrapper and session manager notes
refactor(terminal): rename the modal context check
refactor(ui): take the tooltip form fields from goinfinite/ui
fix(terminal): share the mise toolchain and stop the attach process once
fix(ui): align the install form fields and password button with goinfinite/ui
fix(terminal): use the standard modal header
feat(terminal): run sessions as nobody by default with an own-user option
fix(container): keep nginx configs and certificates root-owned
refactor(ui): take the terminal controls from goinfinite/ui
fix(terminal): add the local bin to PATH and enable truecolor
fix(terminal): refit the pane on resize and render TUI glyphs
fix(ui): set the dropdown color on the marketplace hostname select
fix(terminal): set the UTF-8 locale on the session environment
chore: resolve sonar findings
feat(ui): refresh the overview carousels and adopt the shared accordion
fix(ui): keep the modal form labels and spacing aligned
chore: move the sonar suppression to the flagged line
test(ui): migrate the browser suite to Lightpanda and tier the engines by level
refactor(terminal): drop the attach process ended log
refactor(ui): use Number.parseInt in the file manager state
chore: bump go to 1.27.2
chore(deps): bump go, templ, tk and ui
feat(ui): round the overview tags and tint the filter and pagination dropdowns
fix(files): reject a malformed upload files field
chore: float the dev tool pins in mise
docs: note the dev-build rebuild behavior
fix(terminal): drop an exited session from the rail and the table
chore(deps): bump ui to v0.2.7
fix(ui): open the install parameters accordion in the marketplace modals
fix(ui): cut out the overview tag inner labels
fix(ui): set the toast background to os-800/90
fix(ui): hide the overview table pagination on a single page
docs: rewrite the readme around the hosting environment positioning
docs: refresh the hero animation with opencode in the web terminal
docs: add the screenshot guide
docs: add the state and upgrades page
docs: note the coding agent boundary in the security policy
docs: refresh the agent usage skill

0.3.4 - 2026/09/15
chore: update go deps
docs: document the version bump and swag tmp exclusion
chore: bump version
test: start a fresh container for every run and stop it on success
fix: carry the deployment proxy base href in API redirects and the docs link
fix: restart the php web server after the capacity update
test: record the php mapping create under its own timing key
test(runtime): assert the php web server capacity auto-tuning
test(marketplace): install passbolt and assert the pear tool module lifecycle
fix(runtime): report php tool module status from its binary
feat: auto-tune php web server capacity and raise the task completion banner

0.3.3 - 2026/09/12
test(marketplace): enforce https on wordpress redirects
docs: remove the deprecated goreportcard badge
test: add timing budgets for vhost delete and marketplace
test(marketplace): assert wordpress serves over http and https
test(runtime): assert the php virtual host config cleanup on delete
fix(runtime): repair the php virtual host listener map and block
fix(services): report installation check errors
test: install wordpress and uptime kuma from the marketplace
fix(ui): mark the htpasswd language key as a sonar false positive
fix(container): add the language attribute to the welcome page
fix: resolve awk by absolute path
refactor(ssl): drop the unused md5 ownership hash
fix(cron): write the crontab in a private temp directory
fix(php): match wildcard listener maps when creating virtual hosts
docs: add the sonarqube quality gate badge
docs: refresh the root context file
chore: organize the containerignore and exclude agent tooling
chore: organize the gitignore and drop the services entry
docs: trim the agent override
docs: update the development guide
test: make the services catalog test hermetic
chore: ignore the local services checkout
docs: sync the runtime feature map
test: delegate the test fixtures to the tk synthesizer
test: make the unit suites self-contained
test: add the container-backed test suite
fix(services): run the stop steps before stopping the process
fix(account): send the secure access key id on delete
fix(cron): delete the cron by id
fix(envs): define the php webserver constants used by runtime
refactor(runtime): adopt the tk v0.3.6 file clerk contract
refactor: adopt the tk v0.3.6 file clerk contract
docs: add the agent usage skill and README pointer
fix(catalog): scan only manifest files for catalog items
refactor: adopt the tk v0.3.5 file clerk contract
refactor: delegate pagination to tk
refactor: move remaining hashing to the domain helper
refactor: run scheduled tasks with the tk shell timeout
refactor: report apt cache cleanup failures
test: harden infra test setup
refactor: use tk transient database service
fix(ui): report php configs read failures instead of blaming the virtual host mapping
refactor(ui): replace the local alert component with the infinite ui alert
fix(container): enforce https on build curls and document root user per sonar
test(valueObject): align fixtures and messages with current validation behavior
fix(runtime): surface missing php virtual hosts from read configs use case
fix(valueObject): harden php setting names and values against config injection
refactor(valueObject): move strong string hashing from infra into the domain helper
chore: pin additional dev tools in mise
docs: require SIGTERM to stop a detached dev-build session
fix(container): harden image build and dev script per SonarQube
refactor(container): merge test image into multi-stage Containerfile and rework dev-build.sh
fix(files): repair build after failure reason refactor
chore: upgrade go-infinite toolkit to v0.3.3
refactor(ui): delegate php module outcomes to the scheduled tasks popover
refactor(runtime): plan php module updates from the current state in the use case
refactor(mapping): use exported PHP webserver service-name constant
feat(liaison): schedule PHP module updates and split config use cases
refactor(liaison): extract liaison helpers and dedupe operator parsing
docs(cli): record stderr logging constraint
feat(cli): wire PHP update-modules worker command
feat(api): report partial success on php module updates
refactor(valueObject): guarantee non-empty failure reasons
feat(runtime): split PHP config updates into dedicated use cases
feat(scheduledTask): return created task id to callers
fix(valueObject): raise scheduled task output limit to 64KB
refactor(valueObject): validate PHP module names by pattern
refactor(cli): centralize required flag registration errors
docs: add project agent instructions
chore: pin Go and golangci-lint with mise
fix(runtime): use exact PHP module paths and APT packages
fix(runtime): normalize PHP module discovery and skip section headers
test(valueObject): reject compile-time PHP module names
feat(services): support legacy service version label
fix(ui): show loading overlay during htmx navigation
fix(ui): preserve API base path when deleting accounts
fix(container): share toolchain data with non-root services
refactor(ui): align custom service execution fields
fix(services): migrate legacy commands only for install steps
refactor(services): gate legacy migration before command conversion
chore(services): use v2 manifests for OS v0.3.3+
feat(services): support custom start commands and working directories (Issue #274)
fix(services): stop process groups and use suffixed service directories (Issues #293, #297)
refactor(ui): use Infinite UI components for service forms
refactor(ui): refine service form controls and tooltips
fix: use debian slim trixie as base img
fix: ignore logfile when redirected to /dev
chore: bump version
fix: migrate legacy manifest install commands
refactor: use typed command step phases

0.3.2 - 2026/07/29
fix(ssl): auto-select sole vhost on SSL import modal
fix(ssl): prevent `.crt` suffix on derived virtualHostHostname for multi-label hostnames
fix: replace multi select input with goinfinite/ui
fix: reduce tooltip textarea z-index
refactor(ssl): inline dns lookup helper into SslCmdRepo
chore: add root .context.md index

0.3.1 - 2026/07/15
feat: add PrimaryVirtualHostSynchronizer to sync env, conf, db, and PHP vhost on restart
fix: harden primary vhost rename — ssl-safe, restart php-webserver after creation, alias search uses previous host
refactor(vhost): rebuild primary vhost conf from template via VirtualHostHelpers and read server_name via tk FileClerk (no more sed)
refactor(mapping): orchestrate PHP vhost creation in domain use case
feat(runtime): enable php webserver wildcard for new vhosts
fix(envs): rename PrimaryPublicDir, remove PRIMARY_VHOST from required, add SSL prefix to skip dns env
feat: allow ssl delete to hard delete only
fix(services): prevent restart on field-only updates, handle null values and persist fields
fix(internalSetup): create /app/logs/cron, /app/logs/nginx, and /app/.trash at runtime to prevent fuse-overlayfs whiteout accumulation
fix(ui): refresh stale mappings form state
feat: add SKIP_PHP_PROCS_COUNT_UPDATE env var (skip PHP children recalc on startup)
fix(cli): preserve commas in --envs values
fix(api): adopt context-based request timeouts
refactor(dev): upgrade hot-reload websocket handler and exempt it from UI auth
refactor(services): normalize status values and finish process manager migration
refactor(internalSetup): standardize error returns and slog keys
test: normalize test error format and cover primary-vhost sync
refactor(auth): extract AuthenticationHelper to presentation/shared/helper; use errors.Is for sentinel checks
fix(ui): use tkPresentation.NewRequesterIpExtractor (consistent with API; TRUSTED_CIDRS now applies to UI)

0.3.0 - 2026/07/03
fix(internalSetup): lsapi counter and add last edit comment
fix(internalSetup): create /app/html at runtime to prevent fuse-overlayfs whiteout accumulation
refactor(infra): rename webServer package to internalSetup
fix(db): enforce UTC timestamps in gorm NowFunc for all database services

0.2.9 - 2026/04/09
feat(auth): migrate to tk TrustedCidrsReader and add TRUSTED_CIDRS env var
docs(readme): document verbose API panic responses for trusted networks
fix(ssl): clean up stale /validateOwnership mappings before creating new ones
feat(ssl): add SKIP_DNS_OWNERSHIP_CHECK env var to bypass DNS ownership check
refactor(ssl): move mapping repos and ownership path to SslCmdRepo struct fields
docs(readme): add environment variables reference table
chore: update go deps
fix(swagger): add missing dummy imports for swagger annotation compliance

0.2.8 - 2026/03/24
chore: remove temporary echo-swagger replace directive and upgrade to v1.5.2
fix(ssl): wrap SslPrivateKey around tk EnvelopedPrivateKey
fix(ssl): repair altnames filter and add pagination to ssl listing
feat(api): add swagger dto import for account endpoint
feat(ui): add database user and alias shortcut buttons
fix(files): handle root directory in file tree builder
fix(database): use WeakPassword for database user creation
fix(api): read operatorAccountId from echo context in file endpoints
refactor(liaison): migrate manual pagination to tk PaginationParser
refactor(cli): migrate to tk SimpleCliResponseRenderer
refactor(api): migrate to tk LiaisonApiResponseEmitter
refactor(liaison): migrate LiaisonOutput to tk LiaisonResponse
fix: get key path via replace
fix: show error on ssl list error
fix: add primaryKeyColumn to PaginationQueryBuilder calls
fix: sort services by name in ReadFirstInstalledItem
refactor(valueObject): eliminate pure alias files with direct tk usage
feat(files): add file privileges normalizer with ownership resolution
fix(services): use name sort for installable services pagination
refactor(infra): replace PaginationQueryBuilder alias with tk direct usage
test(auth): add security tests with repo constructors
feat(auth): add jwt v5 algorithm validation and api key hash security
refactor: remove obsolete migrateOperatorAccountIdToSri
refactor: use ActivityRecordLevelSecurity const and inline NewSriAccount
refactor: delete presentation wrappers and use tk directly
refactor: migrate infra consumers from wrappers to tk directly
fix: replace panic with ResponseWrapper in files API controller
refactor: add fileClerk field to repo structs for locality of behavior
refactor: eliminate tk type aliases from all layers
chore: add context to every src/ dir
fix: use tk input reader for api
chore: update go and deps

0.2.7.1 - 2025/10/31
fix: remove / from database and runtime hx-get/post to respect base href
fix: add / to footer fragment
chore: update go version

0.2.7 - 2025/10/02
feat: allow account update via username
fix: autologin layout adjustments
fix: custom db connection params
fix: allow for extract .tar.gz on file manager #277
fix: add "delete index.html message" to index.html #278
fix: .trash being shown as file on file manager #279

0.2.6 - 2025/06/06
feat: runtime php run
feat: implement clearable fields for cron and mappings
feat: add dash link to default index
feat: prevent only account deletion
fix: add debug logs to ssl watchdog
fix(api): rename accountId to operatorAccountId
feat(ui): safe prefill user and pass on login via query params
fix(ui): missing capital letters on modals
fix(ui): use UiToolset instead of local utilities
fix(ui): add loading until login finishes redirect
fix(ui): add file.name to file manager update file content
fix(ui): resize code editor when modal is resized
fix(ui): keep file line in active state when selected
fix(ui): code editor height when full screen
fix(ui): php update settings missing vhost

0.2.5 - 2025/05/27
refactor(ui): sidebar
refactor(ui): merge page and presenters
refactor(ui): move state.js to individual embeds
feat(ui): add cloak and loading overlay (from goinfinite/ui)
fix(improvement): lazy load marketplace and services avatar images
fix(bug): database service is creating a default mapping [#261]

0.2.4 - 2025/05/08
feat!: add pagination to database read ops
feat: mappings security rules
feat: add should upgrade insecure requests to mappings
feat: add default index html page
fix: allow multi instances of multi nature services
fix: gorm sqlite memory file spec
fix: typo on vhost type select input
fix: hash gen on ssl ownership check
chore: install (and use) ui and tk projects

0.2.3 - 2025/04/08
refactor: replace BadgerDB with SQLite in-memory
fix(critical): x-bind misplacement on InputClientSide component
fix: remove / from marketplace temp dir
fix: check type of vhost on aliasesHostname ToEntity()
tests: add tests for transientDbSvc

0.2.2 - 2025/04/04
refactor: ssl infra implementation
refactor: ssl watchdog after ssl infra refactor
feat(front): add visual clues on ssl list pages
feat(front): add ca bundle field on import ssl modal
feat: issue valid SSL endpoint and UI button
fix(front): swap self-signed ssl bug
fix: skip aliases on ssl watchdog
fix: vhosts key on ssl create pair
fix: add error enums to auth query
fix: add head routes to public api routes
fix: disable default super admin for first account
fix: remove altNames from create ssl pair
fix: stop uninstall of databases on mktplace uninstall
fix: only remove services without mappings on mktplace uninstall
fix: improve first setup with presentation helper
docs: improve project readme

0.2.1 - 2025/04/01
refactor: vhost and mapping infra implementation
refactor: ssl watchdog
refactor: delete service mappings
feat: add mapping hostname and path to service mapping auto create
feat: add support for wildcard vhosts
feat: add custom response code to url mappings
feat: add marketplace item reference to mappings
fix: aliases addition replacing parent ssl
fix: remove mappings and ssl files when vhost is deleted
fix: move vhost aliases to parent row
fix: remove vhost removal from ssl pair

0.2.0 - 2025/03/25
refactor(front): file manager with HTMX+Alpine.js
fix: missing service name on mapping targetValue input

0.1.9 - 2025/03/10
fix(front): file manager permissions and account sudoers
feat: add WorkingDir property to CreateInstallableService DTO

0.1.8 - 2025/01/24
refactor(front): overview page with HTMX+Alpine.js
feat: add time to the overview chart tooltip
feat: allow for o11y overview without resource usage
fix: file manager download files bug
fix: update service table on events
fix: fix start/stop button colors
fix: cron routing from previous ui
fix: replace the storage usage area chart with a line chart
fix: remove unixFile SRI and use record details instead
fix: reorder the OS system info tags

0.1.7 - 2025/01/06
fix(front): install params section on marketplace deploy
refactor(front): login page with HTMX+Alpine.js
feat: /setup/ (api and front)

0.1.6 - 2024/12/23
refactor(front): crons page with HTMX+Alpine.js

0.1.5 - 2024/12/06
feat: add all missing security records to write ops
fix: download files with more than 5MB in size
fix: correctly mapping dataFieldName to ensure the marketplace item installation api route works as expected

0.1.4 - 2024/12/06
feat: move marketplace registry to its own git repository
feat: move services registry to its own git repository

0.1.3 - 2024/12/06
feat: manage ssh keys for accounts
feat: add all missing security records to write ops

0.1.2 - 2024/10/26
refactor(front): marketplace page with HTMX+Alpine.js

0.1.1 - 2024/10/22
refactor(front): accounts page with HTMX+Alpine.js

0.1.0 - 2024/10/08
refactor!: migrate/rename speedia to infinite
refactor: os-api banner
refactor: scheduled tasks
feat: add footer bar with resource usage and scheduled tasks
fix: uptime with proc/1 on overview

0.0.9 - 2024/10/04
refactor(front): runtime page with HTMX+Alpine.js
refactor(front): ssls page with HTMX+Alpine.js
feat: chown default dirs after service install/add
feat: add jsonAjax helper
feat: add dev-build.sh script and make file
fix: adjust mapping layout for lower resolutions
fix: bug on match pattern on mappings
fix: bug on error level and error log php update

0.0.8 - 2024/09/23
refactor(front): databases page with HTMX+Alpine.js

0.0.7 - 2024/09/23
refactor(front): mappings page with HTMX+Alpine.js
feat: opensearch and java support
feat: add OpenMage & Adobe Commerce to marketplace
fix: combine install url with mappings path properly

0.0.6 - 2024/08/22
feat: activity records
feat: limit login attempts by ip address

0.0.5 - 2024/08/20
refactor: api and cli controllers to use services layer
feat: add log handler middleware
fix: supervisorctl auth error when using cron
refactor: unify runtime controllers with service layer
refactor: unify services controllers with service layer
refactor: unify authentication controllers with service layer
refactor: unify account controllers with service layer
refactor: unify cron controllers with service layer
refactor: unify database controllers with service layer
refactor: unify o11y controllers with service layer
refactor: unify ssl controllers with service layer
refactor: unify vhost controllers with service layer
refactor: vos to new format and remove all panics

0.0.4 - 2024/07/17
feat: add async tasks
refactor: marketplace presentation layer

0.0.3 - 2024/07/12
refactor: everything services related
fix: move /_/api to /api

0.0.2 - 2024/07/04
refactor: vhost infra with models
refactor: replace with valid ssl
feat: add restart status to services
feat: accept pkcs1 format for ssl private key
feat: uninstallSteps and files for mktplace
feat: .htaccess auto reload
fix: cron not working
fix: add read only mode middleware
fix: services deactivate loop on read only mode
fix: rename assets of php to php-webserver
fix: .htaccess not being loaded
fix: add missing wp permalink structure
fix: use sni on validation hash curl
fix: is publicly trusted renewal logic
fix: cpu usage calculation us bug

0.0.1 - 2024/05/23
feat: initial release
```
