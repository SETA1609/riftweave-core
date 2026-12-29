# test-setup.ts

Modified: 2026-12-13

Unit specs are not isolated by the Angular builder, so spec files that share a worker share one jsdom and its `localStorage` and `sessionStorage`. A saved language or module then leaked from one spec into the next, and CI failed in different specs depending on the worker count. This file is the global Vitest setup registered in `angular.json`, and it clears both storages before every test. A spec's own `beforeEach` still runs after it, so anything a spec saves in its setup is still there for that test.
