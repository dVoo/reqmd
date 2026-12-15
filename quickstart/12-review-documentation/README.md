# Step 12 — Review documentation

This step is authored on the site: <https://reqmd.dev/quickstart/12-review-documentation/>.

The example tree for this step lives in this directory; the commands that use it
are on the linked page. This directory is a `--results` source, not a standalone
spec root: validate it with the Step 2 tree, e.g.
`reqmd check quickstart/02-trace-your-spec/ --results quickstart/11-verification-results-ctrf/ --results quickstart/12-review-documentation/`.
The fixture carries `reqmd-suppress: [broken-ref]` so a standalone
`reqmd check --strict` of the results directory also exits 0; the combined
invocation resolves and verifies `TEST-002` for real.
