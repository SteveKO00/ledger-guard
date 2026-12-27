Architecture 1. Verified dev base af8c93a91a3d9c418202d3bd89e59c9f117e41bf
after #5 PR #14. Previous merges #10 38d78c5, #11 42313e8, #12 006c714,
#13 931de41. #1–#4 closed with CI evidence. Verify the dev push for #5.
#6 feature/6-local-infra adds Terraform and a disposable GitOps trial.
terraform fmt and bash -n passed. Provider init and lock completed on Linux.
Local validate blocked by denied Unix socket creation. No local Docker.
Use the current PR jobs as evidence and read their results before merge.
