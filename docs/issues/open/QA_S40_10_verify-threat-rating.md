#### QA_S40_10_verify-threat-rating Verify the threat rating across the page and servers
- Priority: medium
- Needs: FE_S40_09_threat-rating-in-bestiary
- Modified: 2026-12-29
- Was: QA_S33_14_verify-threat-rating
- Do: Compare one list of monsters on the page, over HTTP, and through `execute`.
- Done when: the ratings match.
