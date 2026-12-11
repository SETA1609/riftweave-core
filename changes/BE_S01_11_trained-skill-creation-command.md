### BE_S01_11_trained-skill-creation-command Take the trained skill in the creation command (backend)
- Added: the creation draft's `trained_skill`, set on the background step: a skill the background trains starts 20 higher, any other is a problem of that step; `rules` lists each background's `trained_skills`.
- Added: `monster_sheet` takes a monster's `trained_skill`, raising an unwritten skill by the same 20.
