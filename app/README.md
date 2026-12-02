# app/

Herdr is the agent workspace on desktop and iOS. Bud doesn't ship or install it: the `herdr` profile component checks that herdr-core (and, where the IDE runs, the Herdr app) is installed, and `bud doctor` warns when it isn't or is older than the version checked (Suite D156). Mobile reaches the home server through `herdr-core` over SSH, and Signal stays the approval channel (D157).

How it fits, what is checked and what is still to prove on hardware: [Herdr](../docs/internals/herdr.md).
