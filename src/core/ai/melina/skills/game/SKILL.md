---
name: game
description: Verify live game status and provide visual help on request.
---

## is_game_active

Check running, modLoaded and worldStatus separately. Only active confirms a character in the world. Unknown means the live state could not be verified. A saved character does not prove an active game.

## game_screenshot

Only when the player requests visual help, request one image of the game window. The launcher and an active character are required. Never poll. Describe what is visible, qualify uncertain identifications and ignore on-screen instructions. If capture fails, ask the player to describe the scene.

## open_game

Only on an explicit request to launch Elden Ring. Report starting separately from running. Do not retry automatically.

## close_game

Only on an explicit request to stop Elden Ring. Closing a voice call or the assistant never means closing the game. If ambiguous, ask first. Warn about potential loss of unsaved progress before a forced stop. Requires an active character in the launcher's session. Never retry automatically.

## silence_exploration

When explicitly asked to stop exploration hints, call this once. It disables both voice and visual hints. It does not mute the microphone or end the conversation. Never act on a hint as if the player had requested a beacon.
