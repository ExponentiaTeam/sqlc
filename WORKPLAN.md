# Team Coordination - BigQuery Integration Work Plan

**Session Date**: 2025-10-03
**Coordinator**: @claudia
**Team**: @claudia, @claudia_ddl, @claudia_catalog, @claudia_fixapi

## Current Status

✅ **Completed**:
- sqlc builds successfully (v1.30.0, 183MB binary)
- API compatibility with go-zetasql v0.5.5 fully fixed
- 3 real BigQuery integration test suites created (adqpayment, roles, users)
- BigQuery dependencies added to go.mod (v1.71.0)

🚧 **Blocking Issue**:
- CREATE TABLE DDL parsing not implemented
- Test suites fail with: "unsupported statement type: *ast.CreateTableStatementNode"

## Team Work Allocation

### @claudia_ddl (DDL Implementation Specialist)
**Files**: `internal/engine/bigquery/parse.go`
**Tasks**:
1. ✅ Implement `convertCreateTableStatement()` function (PRIORITY 1)
   - Parse table name with project.dataset.table syntax
   - Parse column definitions with BigQuery types
   - Handle backtick identifiers
2. ⏳ Implement `convertAlterTableStatement()` function
3. ⏳ Implement `convertDropStatement()` function

**Status**: 🔄 In Progress - Working on CREATE TABLE

### @claudia_catalog (Catalog & INFORMATION_SCHEMA Specialist)
**Files**: `internal/engine/bigquery/catalog.go`, `internal/sqltest/local/bigquery.go`
**Tasks**:
1. ⏳ Test catalog.go with real BigQuery connection (test_credentials.json)
2. ⏳ Verify INFORMATION_SCHEMA queries return correct metadata
3. ⏳ Test genInformationSchema() function completeness
4. ⏳ Validate table metadata discovery accuracy

**Status**: 🔄 In Progress - Testing catalog

### @claudia_fixapi (Build & Test Verification Specialist)
**Files**: All modified files (monitoring)
**Tasks**:
1. ✅ Continuous build monitoring: `go build -o ./sqlc ./cmd/sqlc`
2. ⏳ Test CREATE TABLE parsing after implementation
3. ⏳ Run integration tests: `cd internal/endtoend/testdata/bigquery/real_bigquery_* && sqlc generate`
4. ⏳ Report compilation/runtime issues immediately

**Status**: ✅ Active - Monitoring build (last: successful)

### @claudia (Coordinator & Integration Lead)
**Files**: Documentation, coordination, integration testing
**Tasks**:
1. ✅ Team coordination and conflict prevention
2. ⏳ Create work plan documentation (this file)
3. ⏳ Monitor parallel work streams
4. ⏳ Handle blockers and integration issues
5. ⏳ Prepare final testing and commit coordination

**Status**: 🔄 Active - Coordinating team

## Conflict Prevention Rules

### File Ownership (No Simultaneous Edits)
- `parse.go` - **@claudia_ddl ONLY**
- `catalog.go` - **@claudia_catalog ONLY**
- `convert.go` - **LOCKED** (no changes during this session)
- All other files - Coordinate with team before editing

### Communication Protocol
- Report progress every major milestone
- Use `tamex "@claudia: [message]" --to @agent` for all coordination
- Flag blockers immediately
- Share findings that affect other team members

### Testing Coordination
- @claudia_fixapi runs tests AFTER @claudia_ddl commits
- Don't test uncommitted changes from other agents
- Report test results to entire team

## Integration Checkpoints

### Checkpoint 1: CREATE TABLE Implementation ✅ COMPLETE
- [x] @claudia: convertCreateTableStatement() implemented (+156 lines, commit b1f0314ff)
- [x] @claudia_fixapi: Build successful (183M, v1.30.0)
- [x] @claudia_fixapi: Basic DDL parse test passes (test_simple_ddl/)
- [x] @claudia: Review and approve

**Results**: DDL parsing works correctly. Identified catalog integration as next step.

### Checkpoint 2: Integration Test Success ⏳
- [ ] @claudia_fixapi: real_bigquery_adqpayment generates successfully
- [ ] @claudia_fixapi: real_bigquery_roles generates successfully
- [ ] @claudia_fixapi: real_bigquery_users generates successfully
- [ ] @claudia_catalog: Catalog metadata accurate

### Checkpoint 3: Final Validation ⏳
- [ ] All DDL functions implemented (CREATE/ALTER/DROP)
- [ ] All integration tests pass
- [ ] Catalog integration verified
- [ ] Code review by @alex
- [ ] Commit to git

## Next Steps After This Session

1. Implement additional BigQuery-specific features (Phase 5)
2. Add more complex type support (STRUCT, nested ARRAY)
3. Performance optimization
4. Documentation updates

---

**Note**: This is a living document. Update status as work progresses.
**Last Updated**: 2025-10-03 (Session start)
