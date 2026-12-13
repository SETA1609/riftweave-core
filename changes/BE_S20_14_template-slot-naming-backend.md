### BE_S20_14_template-slot-naming-backend One name for templates in the core (backend)
- Changed: the core reads a template as `core:template/<key>` and holds one per family; a saved character with an old `core:character_template/` ref is read, and saved, as the new one.
