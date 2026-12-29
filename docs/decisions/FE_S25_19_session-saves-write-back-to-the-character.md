# FE_S25_19_session-saves-write-back-to-the-character

Modified: 2026-12-28

- "When the player saves" needs a control, and there was none: **Save to character** sits in the play banner. [A]
- Actors are compared by value, ignoring key order and undefined fields, so an unchanged game keeps the revision. [A]
- The IndexedDB write-back is covered by the browser spec; the unit specs use the memory store.
