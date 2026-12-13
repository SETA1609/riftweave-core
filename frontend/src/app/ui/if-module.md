# if-module.ts

Modified: 2026-12-09

`*rwIfModule="'id'"` (FE_S22_03) renders its block only while `AppContext.modules()` holds the id, and follows the signal, so checking or unchecking a module shows or hides the block without a reload. Core content is never gated.
