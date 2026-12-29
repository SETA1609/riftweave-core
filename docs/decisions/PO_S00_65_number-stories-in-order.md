# PO_S00_65_number-stories-in-order Number the stories in the order of work

Date: 2026-12-28
Modified: 2026-12-28

- **Decision (owner):** tooling first, then parity with the existing rules, then each new rule with its simple version before its override module, then content, then a redesign and front-end bug fixes. Online play is after 1.0 and last. The story number is the order.
- **Decision:** 1.0 comes before the new rules, because none of them is required by the definition of finished. [A, the owner approved the order as proposed]
- **Decision:** closed issues keep their old ids. A renamed issue's number continues after the highest one ever used under its new story number, so a short id is never reused.
- **Decision:** finished stories live in S00, which keeps their closed checklists so `Needs` still resolves. S03 (diagrams) had no issues left of its own.
