# FE_S25_07_current-character-profile-page Play as the current character

Date: 2026-12-27
Modified: 2026-12-28

- **Decision:** one native select, in the header from 768px and in the menu panel below, so the bar stays one row on phones (FE_S08_23). The navbar mockups have no switcher, so its look is ours. [A]
- **Decision:** a character becomes the profile when the player presses **Play as this character** at the end of creation, not on **Finish** alone. [A]
- **Made with the test-first flow:** three OpenCode workers (glm-5.4, deepseek-v4.1-flash, mimo-v2.6-flash) passed the visible and hidden specs; the smallest was kept, then its select was made native because the screenshots showed the name cut off.
