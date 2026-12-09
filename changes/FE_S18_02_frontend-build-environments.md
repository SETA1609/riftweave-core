### FE_S18_02_frontend-build-environments One typed environment per frontend build
- Changed: the frontend's API, dev console, and service worker come from one typed `Environment` per build (`local`, `local-api`, `container`, `pages`) instead of `define` values; the container no longer builds the dev console on. `npm start` and `app.sh` use `local-api`.
- Added: a level-filtered logger.
