# Next · #37

Implement migration 006 and persistence, then registration/login/logout,
rotation and account lifecycle. Recheck sessions after wallet locks and
before replay; preserve legacy keys. Add bounded pre-auth admission and
negative integration tests. Run gofmt, go vet, make demo test and hosted CI.
Do not merge WIP. Continue #9 after verified closure.

Next: restricted identity routines, atomic registration and session issuance,
then exact credential authorization and HTTP endpoints. Verify migration tests.
