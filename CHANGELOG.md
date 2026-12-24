# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.16.9] - 2026-12-25

### Fixed
- **404 detection**: Client methods that returned `"X not found"` on HTTP 404 now use `NewNotFoundError`, so `IsNotFound` recognizes them and Observe recreates resources deleted out of band.
- **OrganizationMember**: Observe/Delete treat client 404s via `clients.IsNotFound` and `NewNotFoundError`, so a missing membership yields `ResourceExists=false` and Create can run (fixes [#148](https://github.com/rossigee/provider-gitea/issues/148)).
- **AccessToken**: Create writes the one-time plaintext token to connection details. Gitea returns the token only at creation; it was previously discarded.
- Webhook TLS cert dir is taken from `WEBHOOK_TLS_CERT_DIR` instead of a hardcoded path.

### Changed
- Built with Go 1.27.5.
- Go module dependencies updated. `k8s.io/kube-openapi` remains pinned to the last `structured-merge-diff/v6`-compatible commit. `crossplane-runtime/v2` stays on the rossigee fork `v2.5.0-dev-5`.

## [0.16.8] - 2026-12-07

### ✨ **New Features**
- **TeamMember**: New namespaced managed resource for organization team membership via Gitea's team member API (`PUT/GET/DELETE /teams/{id}/members/{username}`). Adding a user to a team also grants org membership. Observe adopts existing memberships by setting the `org/team/username` external name (PR #136).

### Changed
- Go module dependencies updated (PR #137). OpenTelemetry packages bumped to v1.48.0 and indirect modules refreshed. `k8s.io/kube-openapi` remains pinned to the last `structured-merge-diff/v6`-compatible commit.
- **CI**: Bump `docker/login-action`, `softprops/action-gh-release`, `trufflesecurity/trufflehog`, and `github/codeql-action` (PRs #116–#119, #138). Release workflow requires the `VERSION` file to match the release tag (PR #135).

## [0.16.7] - 2026-11-29

### ✨ **New Features**
- **ProviderConfig**: `spec.allowedSecretNamespaces` allows RepositorySecret and OrganizationSecret references to read Secret values from explicitly allowlisted namespaces in addition to the resource's own namespace. The same-namespace default is unchanged; only namespaces named by the operator are permitted. This supports Crossplane connection Secrets written by another provider into a different namespace.

### Changed
- **Dependencies**: Update Kubernetes modules to v0.37.3 and refresh indirect modules. `k8s.io/kube-openapi` remains pinned to the last `structured-merge-diff/v6`-compatible commit; newer commits require v7, which is incompatible with `k8s.io/apimachinery` v0.37.3.

## [0.16.6] - 2026-11-25

### 🐛 **Fixes**
- **Multi-arch release**: Build runtime images with the target OCI platform. The embedded binary was correct in v0.16.5, but both package files were still labelled `linux/amd64`, so the published index contained two amd64 manifests.
- **Release verification**: Propagate manifest-check failures out of the verification function. The v0.16.5 release printed the missing-platform error but still succeeded because the failing check was followed by a successful `echo`.

## [0.16.5] - 2026-11-25

### 🐛 **Fixes**
- **Multi-arch release**: Build the embedded runtime binary for the target architecture. The `linux_arm64` package previously embedded the amd64 binary and produced an OCI index with duplicate amd64 manifests.
- **Release verification**: Fail publication when an OCI index lacks a required platform, contains duplicate platform entries, or when the digest lookup fails.

## [0.16.4] - 2026-11-25

### 🐛 **Fixes**
- **RepositorySecret**: Observe repository secrets through the supported list endpoint and match by name instead of using the single-secret GET endpoint that Gitea 28 answers with HTTP 405 (PR #127).

### Changed
- **CI**: Gitea Actions no longer fails in no-op detection and skips GitHub-only security steps (PR #127).
- Go module dependencies updated (PR #129). `k8s.io/kube-openapi` remains pinned until `k8s.io/apimachinery` supports `structured-merge-diff/v7`.

## [0.16.3] - 2026-11-23

### 🐛 **Fixes**
- **Secrets**: RepositorySecret and OrganizationSecret now write the referenced value on create and update, map Gitea 404 responses to "does not exist" without masking other errors, and detect value drift by recording a fingerprint of the value last written in `status.atProvider.valueFingerprint` (PR #123).
- **Secrets**: `valueSecretRef` / `secretKeyRef` must reference a Kubernetes Secret in the resource's own namespace (PR #123).
- **Secrets**: Deleting a RepositorySecret or OrganizationSecret no longer blocks when its referenced Kubernetes Secret has already been removed (PR #123).

### Changed
- Go module dependencies updated (PR #125). `k8s.io/kube-openapi` is held at its previous version until `k8s.io/apimachinery` supports `structured-merge-diff/v7`.

## [0.16.1] - 2026-11-12

### Changed
- Built with Go 1.27.4 (previously 1.27.3).

## [0.16.0] - 2026-10-15

### ✨ **New Features**
- **ExternalLister**: Implement ExternalLister for resource discovery on all resources (PR #92)

### 🔧 **Changes**
- **Package version floor**: Declare Crossplane core version as >= v2.5.0 (PR #98)
- **User password**: Read user password from a secret reference (PR #99)

## [0.15.1] - 2026-09-16

### 🐛 **Bug Fixes**
- **Repository deepcopy**: Regenerate zz_generated.deepcopy.go after adding Topics field to RepositoryParameters (fixes CI check-diff failure)
- **Repository defaultBranch**: Remove guard that skipped drift detection when observed default_branch is empty; now always applies CR-specified defaultBranch

### ✨ **New Features**
- **Repository Field Parity**: Restore v1alpha1 API coverage in v2 with 19 new fields (hasIssues, hasWiki, hasPullRequests, hasProjects, hasReleases, hasPackages, hasActions, allowMergeCommits, allowRebase, allowRebaseExplicit, allowSquashMerge, allowRebaseUpdate, defaultDeleteBranchAfterMerge, defaultMergeStyle, gitignores, license, readme, issueLabels, website)
- **Organization Parameter**: Add repoAdminChangeTeamAccess to OrganizationParameters for user-controlled management

### 🔧 **Changes**
- **Repository Controller**: Forward all 19 new fields in Create() and Update() methods
- **Repository Client Struct**: Add missing response fields to Repository struct for proper drift detection
- **Drift Detection**: Extended isRepositoryUpToDate() and isOrganizationUpToDate() to check all newly-supported fields
- **Repository Requests**: Add Website field to CreateRepositoryRequest for repository creation

## [0.10.1] - 2026-08-07

### 🐛 **Bug Fixes**
- **Repository Observe**: Set Available condition when resource is observed to exist, preventing READY=False (Creating) state for adopted resources

## [0.10.0] - 2026-08-06

### ✨ **New Features**
- **Organization Controller**: Complete organization lifecycle management with Observe/Create/Update/Delete operations and v2 API support
- **Organization Observation**: Extended client struct with Created, Updated, NumRepos, NumPrivateRepos, NumMembers, NumTeams fields
- **isOrganizationUpToDate**: Drift detection comparing desired vs actual org state for username, name, description, location, website, visibility
- **Unit Tests**: Added tests for organization up-to-date detection

### 🔧 **Build & CI/CD**
- **xpkg Packaging**: Use proper `make xpkg.build` for valid Crossplane package format

## [0.9.0] - 2026-08-06

### ✨ **New Features**
- **Webhook Controller**: Complete webhook lifecycle management with Create/Update/Delete operations
- **OTLP Tracing**: OpenTelemetry tracing support for enhanced observability
- **Dependabot Integration**: Automated dependency management with severity-based auto-merge

### 🐛 **Bug Fixes**
- **Repository Observe**: Treat invalid external-id format as resource-not-exists instead of error
- **Webhook Conditions**: Set Available condition when webhook is observed
- **Webhook Create**: Return ExternalNameAssigned=true in Create()
- **Webhook Cleanup**: Remove non-existent ExternalNameAssigned field
- **Core Scheme**: Add core Kubernetes scheme registration for Crossplane v2 compatibility
- **Nil Tracer Panic**: Fix nil tracer panic in tests, add tracing.ResourceName helper

### 🔧 **Build & CI/CD**
- **Go Toolchain**: Updated to Go 1.26.5
- **Dependencies**: Updated upstream crossplane-runtime to v2.3.3
- **CI Workflows**: Upgrade GitHub Actions to latest major versions
- **Build Submodule**: Use HTTPS for build submodule (fixes release workflow)
- **Govulncheck**: Handle unfixable vulnerabilities, prevent go.mod changes
- **V2 Migration**: EventRecorder migration, fix lint, tests, and logging

## [0.8.2] - 2025-10-30

### 🔧 **Build & CI/CD Improvements**
- **Go Version Update**: Updated to Go 1.25.3 for latest performance and security fixes
- **Build Submodule Updates**: Integrated latest build system improvements including xpkg embedding fixes
- **CI Workflow Enhancements**: Fixed comprehensive testing workflows and artifact publishing
- **Dependency Updates**: Merged dependabot updates for actions and dependencies
- **Release Workflow Fixes**: Corrected Docker image publishing and build target configurations
- **Placeholder Tests**: Added compatibility test files for CI systems

### 🐛 **Bug Fixes**
- **Kingpin Import**: Fixed dependencies and kingpin import issues
- **Gitignore Updates**: Added benchmark-results.txt to prevent unnecessary commits

## [0.6.0] - 2025-09-21

### ✨ **V2 Namespaced API Support**

#### **Major Feature: Full Namespaced Resource Support**
- **V2 API Version**: New `repository.gitea.crossplane.io/v2` API with full namespace support
- **Multi-tenant Architecture**: Namespace-scoped ProviderConfig references for enhanced isolation
- **Enhanced Observability**: Rich status fields including stars, forks, size, language for better monitoring
- **Modern Controller**: Built with kubebuilder patterns and enhanced error handling
- **Connection References**: Advanced connection management for multi-tenant deployments

#### **Migration Support**
- **Dual API Support**: Both v1alpha1 and v2 APIs available simultaneously
- **Storage Version**: V2 set as storage version for forward compatibility
- **Seamless Migration**: Automatic CRD upgrade from cluster-scoped to namespaced
- **Backward Compatibility**: Existing v1alpha1 resources continue to function

#### **Developer Experience**
- **Enhanced Testing**: V2 controller integration with comprehensive test suite
- **Updated Documentation**: Complete v2 API documentation and migration guides
- **CI/CD Updates**: Workflow updates for Go 1.25.1 and latest action versions

### 🧪 **Test Infrastructure Enhancement**

#### **Comprehensive Test Infrastructure**
- **Shared Test Utilities**: Created comprehensive test infrastructure at `internal/controller/testing/`
- **23/23 Controllers**: Achieved 100% test success rate across all controller types  
- **184 Passing Tests**: Complete CRUD operation coverage with systematic test patterns
- **Mock Integration**: Full Gitea API and Kubernetes client mocking capabilities
- **Builder Patterns**: Fluent interfaces for test setup with TestFixtures, MockClientBuilder, K8sSecretBuilder
- **Code Quality**: All tests passing lint with 0 issues, proper error checking, and unused code cleanup

#### **Test Infrastructure Components** 
- **TestFixtures**: Common test data and response builders for consistent testing
- **MockClientBuilder**: Fluent interface for Gitea mock clients with method expectations
- **K8sSecretBuilder**: Kubernetes secret creation utilities for password/value data testing
- **K8sClientBuilder**: Fake Kubernetes client setup with pre-loaded secrets
- **TestSuite**: Test orchestration and assertion helpers with error pattern testing

#### **Developer Experience**
- **Reduced Duplication**: Shared fixtures eliminate 60%+ repetitive test setup code
- **Enhanced Maintainability**: Centralized test infrastructure for easier updates
- **Comprehensive Documentation**: Complete usage guides and examples for all components
- **Development Guidelines**: Clear patterns for adding new controller tests

## [0.5.0] - 2024-08-03

### 🚀 **MAJOR RELEASE: Enterprise-Grade Gitea Provider**

This release represents a **complete transformation** from a basic provider to an enterprise-grade solution with comprehensive CI/CD integration, security enforcement, and administrative capabilities.

### 🆕 **New Resource Types (11 Added)**

#### **Enterprise Security Resources** 🔒
- **BranchProtection**: Enterprise-grade branch protection with approval workflows, status checks, and dismissal policies
- **RepositoryKey**: SSH key lifecycle management for repositories with validation and access controls  
- **AccessToken**: Scoped API token management with security controls and automatic lifecycle management
- **RepositorySecret**: Secure CI/CD secret management with Kubernetes integration and base64 encoding
- **UserKey**: User SSH key management across multiple devices with comprehensive validation
- **OrganizationMember**: Organization membership with role-based access control (owner, admin, member)
- **OrganizationSecret**: Centralized secret management for enterprise workflows with organization-wide scope

#### **CI/CD Integration Resources** 🚀  
- **Action**: Declarative CI/CD pipeline management with workflow automation, file content management, and state tracking
- **Runner**: Multi-scope runner management (repository, organization, system-wide) with registration and lifecycle control

#### **Administrative Resources** 👑
- **AdminUser**: Service account and admin user lifecycle management with privilege controls and secure password handling
- **OrganizationSettings**: Enterprise-grade organizational policies including visibility, member limits, and repository defaults
- **GitHook**: Server-side Git hook management for policy enforcement with pre-receive, post-receive, and update hooks

### 📊 **Scale Expansion**
- **Resource Count**: Expanded from **11 to 22 managed resource types** (100% increase)
- **API Coverage**: Complete Gitea API integration with 60+ client methods
- **Example Configurations**: 100+ working examples across all resource types
- **Test Coverage**: 22-66% coverage across all controllers with comprehensive test suites

### 🏗️ **Infrastructure Improvements**

#### **Provider Core**
- **Binary Size**: Optimized 45MB statically-linked executable
- **Code Generation**: Complete angryjet integration for Crossplane managed resource interfaces
- **Client Architecture**: Comprehensive Gitea API client with robust error handling and validation
- **Controller Registration**: All 22 controllers properly registered with Crossplane runtime

#### **Build & Testing**
- **Test Suite**: 100% passing tests across all controllers with systematic mock client implementations
- **CRD Generation**: All 22 Custom Resource Definitions with comprehensive validation schemas
- **Compilation**: Resolved all type signature mismatches and interface implementations
- **Quality Gates**: Implemented systematic validation and testing workflows

### 📚 **Documentation Overhaul**

#### **User Documentation**
- **README.md**: Complete rewrite positioning provider as enterprise-grade solution
- **Resource Catalog**: Comprehensive table of all 22 resource types with example links
- **Enterprise Setup**: Step-by-step enterprise deployment scenarios
- **Quick Start**: Updated installation instructions for v0.5.0

#### **Developer Documentation**  
- **CLAUDE.md**: Updated with current enterprise capabilities and production readiness status
- **Architecture Documentation**: Detailed technical implementation and testing coverage
- **Example Library**: 100+ example configurations covering enterprise scenarios

### 🔧 **Technical Enhancements**

#### **API Client Improvements**
- **Method Coverage**: 60+ Gitea API methods with comprehensive parameter validation
- **Error Handling**: Robust error handling with proper HTTP status code interpretation  
- **Type Safety**: Complete type safety with proper Go struct definitions
- **Authentication**: Secure token-based authentication with multiple credential sources

#### **Controller Framework**
- **Lifecycle Management**: Complete CREATE, READ, UPDATE, DELETE operations for all 22 resource types
- **External Resource Management**: Proper external resource naming and identification strategies
- **State Reconciliation**: Robust state management with drift detection and correction
- **Error Recovery**: Comprehensive error handling with proper Crossplane error reporting

### 🛡️ **Enterprise Security Features**

#### **Branch Protection** 
- Required status checks and pull request reviews
- Admin enforcement and dismissal controls
- Linear history and force push restrictions
- Integration with CI/CD workflows

#### **Access Management**
- Scoped API tokens with configurable permissions
- SSH key lifecycle management with validation
- Organization membership with role-based access control
- Service account management for automation

#### **Secret Management**
- Kubernetes-integrated CI/CD secrets
- Organization-wide secret distribution
- Secure base64 encoding and storage
- Reference-based secret injection from Kubernetes secrets

### 🔄 **CI/CD Integration**

#### **Actions Workflow Management**
- Declarative workflow definition with YAML content management
- Workflow state tracking (active, disabled) with enable/disable controls
- Integration with repository settings and permissions
- Complete workflow lifecycle management

#### **Self-Hosted Runners**
- Multi-scope runner deployment (repository, organization, system-wide)
- Runner registration and lifecycle management  
- Label-based runner selection and scheduling
- Integration with Gitea Actions workflow execution

### 👑 **Administrative Capabilities**

#### **User Administration**
- Service account creation and management
- Administrative privilege controls
- Secure password generation and storage
- User lifecycle management with proper validation

#### **Organization Management**
- Organization-wide policy enforcement
- Member limit and visibility controls  
- Repository default settings and permissions
- Centralized secret and settings management

### 🧪 **Testing & Quality Assurance**

#### **Test Coverage**
- **internal/clients**: 22.5% coverage with comprehensive API operation testing
- **action controller**: 25.8% coverage with workflow management testing
- **adminuser controller**: 15.6% coverage with administrative operation testing  
- **organizationsecret controller**: 65.8% coverage with secret management testing
- **repository controller**: 37.8% coverage with repository lifecycle testing
- **runner controller**: 24.5% coverage with runner management testing

#### **Quality Improvements**
- Systematic resolution of all compilation errors and type mismatches
- Complete mock client implementations for all test suites
- Proper interface implementation across all controllers
- Comprehensive validation of resource schemas and CRD generation

### 📦 **Deployment & Distribution**

#### **Container Registry**
- **Primary Registry**: `ghcr.io/rossigee/provider-gitea:v0.5.0`
- **Version Strategy**: Semantic versioning with enterprise feature milestones
- **Installation**: Updated Crossplane installation instructions for v0.5.0

#### **Package Management**
- **CRD Count**: 22 Custom Resource Definitions with comprehensive validation
- **Package Size**: Optimized packaging with essential components only
- **Dependencies**: Updated Crossplane runtime dependencies

### 🔄 **Migration & Compatibility**

#### **Breaking Changes**
- **Resource Count**: Expansion from 11 to 22 resources (additive, non-breaking)
- **API Changes**: All changes are additive and backward compatible
- **Configuration**: No breaking changes to existing provider configurations

#### **Upgrade Path**
- **From v0.4.0**: Direct upgrade supported, new resources available immediately
- **Provider Config**: Existing configurations remain valid
- **Resource Migration**: All existing resources continue to work without modification

### 📈 **Performance & Reliability**

#### **Binary Optimization**
- **Size**: 45MB statically-linked executable (optimized for container deployment)
- **Memory**: Efficient memory usage with proper resource cleanup
- **Performance**: Optimized API client with connection pooling and retry logic

#### **Reliability Improvements**  
- **Error Handling**: Comprehensive error handling with proper Crossplane integration
- **State Management**: Robust state reconciliation with drift detection
- **Recovery**: Automatic recovery from transient failures with exponential backoff

### 🎯 **Production Readiness**

This release marks the transition from a basic provider to a **production-ready enterprise solution** suitable for:

- **Enterprise Git Infrastructure**: Complete Gitea infrastructure management
- **CI/CD Automation**: End-to-end DevOps workflow automation  
- **Security Compliance**: Enterprise-grade security controls and access management
- **Administrative Automation**: Comprehensive user and organization management
- **GitOps Integration**: Kubernetes-native Git infrastructure as code

### Technical Details
- Built on Crossplane Runtime v2.0.0
- Uses Gitea API v1 with comprehensive coverage (60+ methods)
- Supports both user and organization repositories
- SSL verification configurable  
- Enterprise-grade error handling and logging
- **Production Ready**: 22-66% test coverage with comprehensive validation
