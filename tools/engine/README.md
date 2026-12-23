# Tests against the real game

The tests of the `orders` package named `TestEngine_*` write an order file, let
the original game generate the turn, and check that the orders were executed.
They are skipped unless `HOUSTON_ENGINE_DIR` is set.

The game is not distributed with this repository. You need a directory with your
own copy of:

- `stars.exe` (2.6 JRC4)
- `Stars.ini`, from a Windows directory where the game was started once

Build the image once, then run the tests:

```sh
docker build -t houston-engine tools/engine
HOUSTON_ENGINE_DIR=/path/to/that/directory go test ./orders
```

Each generated turn takes about 5 seconds, container start included. Tests run
in parallel.

`testdata/scenario-engine` holds the starting position: a two player game at year
2400, created with the Humanoid (player 1) and Halfling (player 2) preset races.
