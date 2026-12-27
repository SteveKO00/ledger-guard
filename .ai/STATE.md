Architecture 1. #1 merged via PR #10 at 38d78c58175e46d6cfb8afe4a1e9e37c3ab31c5c.
#2 feature/2-integrity uses that dev base. make test, make chaos, make
reconcile (zero drift) and go vet passed locally. SQL assertions also
distinguish audit exports for 409 and 429 from transfer events.
