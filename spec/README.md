# Corvo API contract (vendored)

`openapi.json` is a copy of the public API contract (version 0.7.0) from
`docs/openapi/openapi.json` of corvo-technology/corvo-nfse (also served at
<https://corvo.tech/openapi.json>). `API-CHANGELOG.md` is the contract changelog and
`API-README.md` the route list (the contract's own `README.md`). The 0.7.0 files
come from the `feat/workspaces-api` branch of that repository.

`test/contract_coverage_test.go` loads this file and fails when an operation of
the contract is not implemented by the SDK. To update after an API change:

`TestContractFields` (`test/contract_fields_test.go`) also fails when a mapped
schema gains a property the SDK type lacks.

```bash
curl -fsSL https://corvo.tech/openapi.json -o spec/openapi.json
go test ./test/ -run TestContractCoverage
```
