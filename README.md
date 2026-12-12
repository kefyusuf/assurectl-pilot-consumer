# AssureCTL Pilot Consumer (disposable)

Synthetic fixture for the post-M5 adoption pilot in
[kefyusuf/assurectl#38](https://github.com/kefyusuf/assurectl/issues/38)
(plan: `docs/pilot-validation-plan.md` in that repository). Contains no
production code and no real data. **Delete or archive after the pilot.**

## What this repo is for

One disposable consumer repository exercising the self-hosted
AssureCTL App end to end:

- CI (`.github/workflows/ci.yml`, copied from
  `examples/app-producer/ci.yml` in the main repository) runs the test
  suite and uploads the `assurectl-evidence` artifact with a relayed
  OIDC token.
- A locally running `assurectl-app` (built from the main repository)
  posts the required `assurectl` check from outside this repository.

## Owner setup steps (only steps requiring the repo owner)

1. Register a GitHub App per `docs/guides/self-hosting.md` in the main
   repository: permissions `checks: read & write`, `contents: read`,
   `actions: read`, `pull_requests: read`; subscribe to **Pull request**
   and **workflow_run** events; webhook URL = your tunnel
   (e.g. `https://<tunnel>/webhook`); note App ID, private key, client ID.
2. Install the App on this repository only.
3. Set repository variable `ASSURECTL_OIDC_AUDIENCE` to the App client ID
   (Settings → Secrets and variables → Actions → Variables).
4. Branch protection on `main`: require the `assurectl` check.
5. Run the App locally in wired mode (guide §3) with
   `--api-base-url https://api.github.com`, keeping the tunnel up.

Then open the pilot pull requests (passing, then intentionally
failing `Add`), and record the friction log against the plan's gate
criteria in the main repository.
