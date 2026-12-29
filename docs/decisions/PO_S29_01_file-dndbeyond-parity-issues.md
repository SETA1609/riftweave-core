# PO_S29_01_file-dndbeyond-parity-issues File the D&D Beyond gaps and the campaign manager as stories

Date: 2026-12-06
Modified: 2026-12-07

- **Decision** (owner, 2026-12-05/06): file what the app misses for parity with D&D Beyond, and a campaign manager in which campaigns work like modules, as stories S29 to S31 and one issue in S25.
- **The comparison** [V 2026-12-05, the open issues and the web app's routes, against dndbeyond.com: its campaigns page, the Maps VTT pages, and the 2026 development roadmap]. Already filed, so not filed again:
  - character creation, the roster, and the profile (S25); level-up and perks in play, item lookup, and the action menu (S08); the sheet design (S22);
  - the SRD as a wiki and a PDF (S21); custom monsters and templates (S20); rooms and the battle grid (S10);
  - content volume (S13, S14, S17).
- **Filed:**
  - **S29:** campaigns and homebrew as modules (both are GM content packed as a module), and saved encounters with a difficulty.
  - **S30:** the game log and maps.
  - **S31:** optional accounts, sync, and share links.
  - **FE_S25_08:** inventory, equipment, and coins on the sheet; the stored actor already holds them [V 2026-12-06, `common.json`].
- **Campaigns** [A, the owner did not choose]:
  - The module format has `exits` with conditions from the start, so a campaign may branch; a straight campaign is one exit per chapter.
  - The first page is the GM's only. The players' view (handouts, a journal) waits for rooms (S10) and is filed with them.
  - A campaign is content in a module. Where the table is (chapter, flags, cues, notes) is session state, kept as the encounter and the bestiary are, so it replays and exports.
- **Not filed:**
  - A chat bot like Avrae: the MCP server and the HTTP API already open the core to one [A].
  - A marketplace: the content is open.
- **Size:** this PR has 20 counted files: three stories, fifteen issues, the stories index, and this decision. Homebrew went into S29 beside campaigns, both being content packed as a module, which keeps it at the limit. The indexes, the S25 row, and the changelog fragment change five lines or fewer each.
