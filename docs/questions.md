# Open questions for the user

Remove a question once it's answered, and record the answer as an ADR in `decisions/` or as a finding.

1. pure-ftpd starts through sudo, so the automated tests couldn't start it here. To check it end to end, run `sudo -v`, then `scripts/smoke.sh --p5` within sudo's timeout.
