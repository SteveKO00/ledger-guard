Local Docker absent. Terraform provider needs Unix sockets unavailable in the
restricted shell. Use make emulator, make infra-test and make gitops-test on
the isolated Linux runner. Require evidence, including the actual cluster
measurements and successful rollback, before marking #6 complete.
