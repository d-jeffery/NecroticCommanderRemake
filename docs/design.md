# Necrotic Commander: design

A remake in Go and Ebitengine of the js13k 2022 game [Necrotic Commander](https://js13kgames.com/2022/games/necrotic-commander) ([source](https://github.com/js13kGames/necrotic-commander)).

For code structure and platform builds, see [ARCHITECTURE.md](../ARCHITECTURE.md).

The rules follow the original unless this document says otherwise. The controls are new: spells are cast with gestures instead of spell buttons. Phones come first, and the same game also runs in the browser and on PC.

Values marked † are new starting points that have not been playtested. All others come from the original's `game.js`.

## Game rules

You are a necromancer on a fixed tower near the bottom of a portrait battlefield. Peasants enter from the top in waves. The game ends when your health reaches 0, and your score is the wave you reached.

- **Waves:** wave N has N peasants. The next one starts within 2 seconds of the last kill.
- **Graves:** 42, in 6 columns of 7, with a gap down the middle for the path. Each grave holds one corpse. All graves refill every 10 waves, except in Certain Death mode.
- **Necromancer:** 100 health, 100 maximum mana, regenerating 5 mana every 2 seconds. Health does not regenerate.

### Spells

| Spell | Mana | Effect |
|---|---|---|
| Nether Bolt | 10 | 50 damage to the first unit hit, including your own zombies. 0.5 s cooldown. |
| Drain Soul | 0 | One peasant at a time loses 12 health/s and gives you 10 mana/s. Its top speed drops to 3 units/s. Lasts until it dies or you pick another. |
| Raise Dead | 10 | Turns a full grave into a zombie. |
| Corpse Bomb | 20 | Destroys one of your zombies. Deals 175 damage within 4 units and 75 from there out to 8, zombies included, and knocks survivors back. |

### Units

| Unit | Health | Top speed | Behaviour |
|---|---|---|---|
| Peasant | 100 | 5 to 6 units/s | Attacks the nearest zombie, or the tower if there are none. When zombies outnumber peasants, the peasants huddle together, on the field below the wave number. |
| Zombie | 150 | 5 to 6 units/s | Attacks the nearest peasant, or wanders if there are none. |

### Modes

- **Guided:** teaches one spell per wave: Nether Bolt in wave 1, Drain Soul in wave 2, Raise Dead in wave 3 and Corpse Bomb in wave 4. At the start of each of those waves the game pauses on a card that names the spell, its gesture and its effect, and a tap starts the wave. A spell does nothing until its wave, without spending mana or flashing the mana bar. Wave 10 pauses the same way to explain the grave refill. After that it plays like Endless. (The original taught at waves 1, 3 and 5.)
- **Endless:** no instructions.
- **Certain Death:** no instructions, and graves never refill.

## Controls

### Gestures

| Gesture | Spell |
|---|---|
| **Flick** from the casting zone | Nether Bolt, from the tower in the direction of the flick |
| **Hold** a peasant | Drain Soul. It continues after you let go. |
| **Tap** a grave, or **drag** across several | Raise Dead on each full grave touched, while mana lasts |
| **Double-tap** a zombie | Corpse Bomb |

The **casting zone** is the strip below the lowest row of graves, around the tower, where a thumb naturally rests. Only flicks that start there throw bolts, so a fast drag across graves is never mistaken for one.

### Recognition rules

Distances are in world units. One unit is roughly 1.5 mm on a typical phone.

| Gesture | Recognised when † |
|---|---|
| Tap | Released within 0.25 s, having moved less than 2 units |
| Double-tap | Second tap on the same zombie within 0.3 s |
| Hold | Pressed for 0.25 s, having moved less than 2 units |
| Flick | Starts in the casting zone, moves at least 4 units, and is released within 0.3 s |
| Drag | Starts outside the casting zone and moves at least 2 units before becoming a hold |

- **Target size:** sprites are 3 units wide, too small for a finger. Use a 5-unit touch area † and pick the nearest target when areas overlap.
- **Priority:** a unit standing on a grave is picked before the grave. A single tap on a zombie does nothing.
- **Multi-touch:** each finger is tracked separately, so one thumb can flick while the other raises zombies.
- **Aim assist:** a flick within 10° † of a peasant snaps to it.
- **Cooldown:** a flick during the bolt cooldown is remembered, and fires when the cooldown ends. Only the latest one is kept. †
- **Feedback:** show a trail under the finger, highlight the picked target, and flash the mana bar when a spell can't be afforded.

### Browser and PC

The mouse makes the same gestures, with the left button acting as one finger. Touchscreens on PCs and in browsers use touch input.

For precise aiming, and for anyone who finds gestures difficult, the original scheme will also be available (not built yet): press **1** to **4** to ready Nether Bolt, Drain Soul, Raise Dead or Corpse Bomb, then click a target. **Esc** returns to gestures, and a second press returns to the intro.

No spell may depend on multi-touch, because a mouse has only one pointer.

## Screen

- **Resolution:** 720x1280 portrait. World units are 16 pixels, giving a 44x80 unit field plus small side margins.
- **Wide screens:** keep the portrait shape and fill the sides with the background colour.
- **HUD:** there are no spell buttons. The wave number goes at the top. The health and mana bars go at the bottom, below the field, where they stay in view next to the tower. Thumbs resting in the casting zone may cover them, so check this on a phone. Keep everything clear of notches, rounded corners and the system gesture area at the bottom edge.

### Scenes

- **Intro:** shown at launch, with **Guided**, **Endless** and **Help** buttons.
- **Help:** lists the gesture and effect of each spell. **Back** returns to the intro.
- **Game buttons:** a game has two small buttons in its top corners. They work like the other buttons, and a finger that goes down on one never casts a spell.
  - **Menu** (top left) returns to the intro, ending the game. **Esc** does the same.
  - **Help** (top right) pauses the game and shows the help scene. Its **Back** button, or Esc, returns to the same game.
- **Buttons** work on release, if the finger went down on the same button. Sliding off cancels.

## Layout and movement

- **Positions**, in world units from the top left: graves at x = 4, 10, 16, 28, 34 and 40, with rows every 6 units from y = 14 to 50. The necromancer is at (22, 58). The casting zone starts at y = 52.5.
- **Movement:** units steer towards their target and push apart when they overlap. This replaces the original engine's physics.
- **Restart:** after a loss, a tap starts a new game in the same mode, but only after one second, so that a stray tap doesn't skip the result. Guided lesson cards wait one second before a tap dismisses them, for the same reason.

## Differences from the original

- **Contact damage is per second.** The original dealt damage on every frame of contact: about 60/s to the tower, and up to 120/s between units. Start at 60/s for both † and tune from there.
- **Corpse Bomb works with exactly 20 mana.** The original needed more than 20.
- **You can return to the menu**, with the Menu button or Esc. The original only restarted the same mode.
- **Holding no longer fires repeated bolts.** Each bolt takes a flick.

## Open questions

- **Art and sound:** can the original sprite sheet be reused? The original repository's MIT licence names only the author of its engine, LittleJS, so ask the game's author first. The original sounds are ZzFX parameters, so they would need to be rendered to audio files or recreated.
- **Balance:** gestures make raising several zombies faster and firing bolts slower. Playtest before changing costs.

## First playable version

Built: intro and help screens, and Guided and Endless modes with placeholder shapes, waves, all four spells, all gestures, and game over with restart. Next, test it on a real phone in the browser before adding art, sound and the other modes, because the gesture thresholds can't be judged with a mouse.
