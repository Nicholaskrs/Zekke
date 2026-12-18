# Workflow: writing tests

A service test does what a careful reviewer does by hand: look at the data
before the call, run it, then look at every row of every table the call
could have touched and confirm that exactly the expected rows changed and
nothing else did.

## What gets tested where

| Code | Test location | Kind |
| --- | --- | --- |
| Services (`modules/*/svc`) | `test/service/<m>_service_test.go`, `package service_test` | Against real PostgreSQL 16 (Testcontainers) |
| Helpers, auth, API helpers, middleware, routes, config | next to the code, `<file>_test.go` | Plain unit tests, no DB |
| Migration + seed on MySQL | `test/database/` | Slow; skipped with `-short` |

Service tests need Docker running. `test/service/testmain_test.go` starts one
container per package run via `fixture.RunMain(m)`; each `NewXxxFixture(t)`
creates and migrates an isolated database.

## Rules

These are house rules. AI agents in particular tend to "improve" them away;
do not. Each has a reason.

### 1. Seed once per test function; cases run in order

Create the fixture and seed the data **once**, before the case table. Every
case runs against the same database, in order, and sees what earlier cases
left behind.

- Do not create a fixture or re-seed inside `t.Run`.
- Do not reset, truncate or clean up between cases.
- Do not add `t.Parallel()`.

*Why:* when someone adds a new kind of row to the seed (a soft deleted user, an
expired token), every existing case runs against it for free and proves the
new row is left alone. Running in order also tests what real use does: a
replayed refresh token, deleting the same user twice, a duplicate of a row an
earlier case created. Case order is part of the test; when a case depends on an
earlier one, say so in a comment above the case table.

### 2. Refer to seeded rows through what the seed helper returns

Every `SeedXxx` / `SeedXxxs` helper returns the rows it created. Keep the
result in a `seedXxx` variable and take IDs from it:

```go
seedUsers := f.SeedUsers(t, []fixture.UserRow{
	{Username: "target"},
	{Username: "bystander"},
})

input: input{UserId: int(seedUsers[0].ID)},   // yes
input: input{UserId: 1},                      // no: depends on insert order and sequences
```

- An ID that refers to a seeded row always comes from a `seedXxx` variable.
- An ID that refers to no row gets a named constant with a comment saying why
  there is no row: `unknownID`, `callerAdminID` (the admin lives in another
  module), `unassignedUserID`.
- Natural keys the test chose in the seed (usernames, group codes, raw tokens)
  may be written as literals.
- A new seed helper must return what it created, single and plural
  (`SeedX` returns `*model.X`, `SeedXs` returns `[]*model.X` in input order).

### 3. No case-specific logic inside `t.Run`

The body of `t.Run` is the same for every case. Everything that differs
between cases is **data** in the `testCase`, mostly in `expected`. Never write
checks that only apply to one case:

```go
// No: hidden expectations nobody sees when reading the case table.
if tt.input.UserId == 5 {
	assertEqual(t, "role", "Admin", user.Role)
}
if tt.name == "deletes the user" { ... }

// Yes: the case says what it expects, the loop checks it the same way for all.
{
	name:     "deletes the user",
	input:    input{UserId: int(seedUsers[0].ID)},
	expected: expected{success: true, deletedUser: seedUsers[0].ID},
},
...
if tt.expected.deletedUser != 0 { ... }
```

A condition in the loop may only test a value from `tt.expected` (for example
`if tt.expected.success == true`, `if tt.expected.deletedUser != 0`,
`if tk.FamilyID == tt.expected.revokedFamily`), never a literal ID, name or
input. Values the response should carry go in `expected` too (for example
`user: seedUsers[0]`, then the loop compares `got.UserID` with
`tt.expected.user.ID`).

*Why:* a reader should learn everything a case checks by reading that case.
`if id == ...` branches hide expectations, rot when the seed changes, and grow
into a second, unreadable test.

### 4. Check every table the service touches, directly or not

Every case, including failures and pure reads, checks every row of every table
the service reads or writes, directly or through another module that is not
mocked; which tables those are depends on the service.

### 5. Times set by the call: not before the call started

Take `startAt := helpers.TimeNow()` right before the call. A time the call
sets (created, updated, deleted, used, revoked) must not be before `startAt`:
check it with `assertSetByCall(t, name, startAt, got)` (or
`assertPtrSetByCall` for a nullable column). For an expiry, check against
`startAt.Add(ttl)`. Times nobody changed must be exactly equal to their
previous value. Don't compare with tolerance windows or `time.Now()`.

### 6. Generated values and other modules

- A value the call generates (hash, UUID, random token) is checked as far as
  it can be: the stored password hash verifies against the input password, the
  stored token hash is the hash of the token the call returned, a UUID is not
  empty. Then copy it into the expected row so the rest of the row is still
  compared exactly.
- Mocks: set the `XxxFunc` for every case, assert the input the mock receives
  inside it, count calls, and put the expected count in `expected`.

### 7. Draw the seed as an ASCII table

Above each seed call, draw the seeded rows as a comment table. It is for
people reading the test; keep it in sync with the seed.

```go
// +--------------+-------+-----------+
// | Username     | Role  | DeletedAt |
// +--------------+-------+-----------+
// | target       | User  | NULL      |
// | already-gone | User  | NOW       |
// +--------------+-------+-----------+
seedUsers := f.SeedUsers(t, []fixture.UserRow{ ... })
```

## Building blocks

- **Fixtures** (`test/fixture/<m>.go`): `XxxFixture` holding the real service(s)
  wired to the test DB, mocks for other modules' services, and a query helper.
  `SeedX(t, row)` / `SeedXs(t, rows)` take a `XxxRow` struct where empty fields
  fall back to defaults (`orDefault`, `shortID()`), and return what they created.
- **Query helpers** (`test/fixture/<m>_query.go`): `XxxQuery` with methods such
  as `GetAllUsers()`, `GetAllRefreshTokens()`, `GetAllPrivilegeGroup()` that
  read a whole table (keyed by ID or code) for the before/after comparison, and
  call `q.t.Fatal` on DB errors. When a module gets a new table, add a
  `GetAllXxx` for it.
- **Mocks** (`test/mocks/`): generated by [Moq](https://github.com/matryer/moq)
  from `test/mocks/generate.go`. After changing a mocked interface:
  `go generate ./test/mocks`. Never edit generated mock files by hand.
- **Assertions** (`test/service/assertions_test.go`): `assertEqual(t, name, want, got)`,
  `assertTrue`, `assertFalse`, `assertNil`, `assertNotEmpty`, `assertWithin`,
  `assertSetByCall`, `assertPtrSetByCall`, and `insertedRows(before, after)`
  for the rows a call added. No testify. Add a helper there if you need a new
  kind of check.
- **Trace**: pass `fixture.TestTrace()` as `Trace`.

## Test shape

`TestUserAdminService_DeleteUser` in `test/service/user_admin_service_test.go`
is the reference; copy it. Each case runs in three steps: read the previous
data, run the call, then check every table: build the expected table from the
previous data plus what `expected` says changed, and compare the whole table.

```go
func TestUserAdminService_DeleteUser(t *testing.T) {
	type input struct { ... }
	type expected struct {
		success        bool
		errorCode      int
		privilegeCalls int
		deletedUser    uint   // ID of the user the call soft deletes
		revokedTokens  []uint // IDs of the refresh tokens the call revokes
	}
	type testCase struct {
		name     string
		input    input
		expected expected
		// mock outputs for this case
	}

	f := fixture.NewUserFixture(t)

	// +--------------+-----------+
	// | Username     | DeletedAt |
	// ...
	seedUsers := f.SeedUsers(t, ...)
	seedRefreshTokens := f.SeedRefreshTokens(t, ...)

	// Cases are sequential: "target" is only deleted by the success case.
	tests := []testCase{
		{
			name:     "rejects a caller without the privilege",
			input:    input{UserId: int(seedUsers[0].ID), ...},
			expected: expected{errorCode: http.StatusForbidden, privilegeCalls: 1},
		},
		{
			name:  "soft deletes the user and revokes its refresh tokens",
			input: input{UserId: int(seedUsers[0].ID), ...},
			expected: expected{
				success:        true,
				privilegeCalls: 1,
				deletedUser:    seedUsers[0].ID,
				revokedTokens:  []uint{seedRefreshTokens[0].ID, seedRefreshTokens[1].ID},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// set mocks: assert their input, count calls

			// 1. Previous data.
			beforeUsers := f.UserQuery.GetAllUsers()
			beforeTokens := f.UserQuery.GetAllRefreshTokens()
			startAt := helpers.TimeNow()

			// 2. Run it.
			got := f.AdminService.DeleteUser(context.Background(), &userSvc.AdminDeleteUserIn{ ... })
			assertEqual(t, "DeleteUser() success", tt.expected.success, got.Success)
			assertEqual(t, "DeleteUser() error code", tt.expected.errorCode, got.ErrorCode)
			assertEqual(t, "HasPrivilege calls", tt.expected.privilegeCalls, privilegeCalls)

			// 3. Check everything that might have changed.
			afterUsers := f.UserQuery.GetAllUsers()
			wantUsers := maps.Clone(beforeUsers)
			if tt.expected.deletedUser != 0 {
				deleted := afterUsers[tt.expected.deletedUser]
				assertPtrSetByCall(t, "DeletedAt", startAt, deleted.DeletedAt)
				user := beforeUsers[tt.expected.deletedUser]
				user.DeletedAt = deleted.DeletedAt
				wantUsers[tt.expected.deletedUser] = user
			}
			assertEqual(t, "users", wantUsers, afterUsers)

			afterTokens := f.UserQuery.GetAllRefreshTokens()
			wantTokens := maps.Clone(beforeTokens)
			for _, id := range tt.expected.revokedTokens {
				wantTokens[id] = expectRevoked(t, startAt, beforeTokens[id], afterTokens[id])
			}
			assertEqual(t, "refresh tokens", wantTokens, afterTokens)
		})
	}
}
```

## Other conventions

- Test name: `Test<ServiceName>_<Method>`; case names are lowercase sentences
  describing behavior ("rejects soft deleted user").
- Assert both `Success` and `ErrorCode` for every case.
- Cover: happy path, each input validation, not found, soft-deleted rows,
  no privilege (admin), duplicates, case-insensitivity, and any security
  behavior (token reuse, wrong audience, etc.).
- Booleans compared explicitly here too (`if tt.expected.success == false`).

## Running

```sh
go test ./test/service -run TestUserService_LoginUser   # one test
go test ./test/service                                  # all service tests
go test -race ./test/service
go test ./server/... ./base/... ./util/config ./api     # no-Docker tests
```
