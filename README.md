# pio

A Go package that emulates the RP2040's PIO hardware.

See the [examples](examples/README.md) for usage.

![demo gif of the differentialManchester example](examples/differentialManchester/demo.gif)

## Features, Accuracy, and Limitations

### Features

- Multiple electrically-interconnected RP2040s.
- Complete PIO block (all state machines).
- GPIO feature simulation (pull-ups, pull-downs, overrides).
- Cycle-accurate emulation.
- Support for clock-dividers.
- Usable inside of test suites or as part of another program.
- Provides errors in potentially unintended scenarios (such as performing an undefined operation, or using the value of an uninitialised register).

### Accuracy

This emulator has been made as accurate as possible to the real RP2040's hardware.
However, it does not simulate any analogue components of the RP2040, such as the output drive strength, output slew rate, or input hysteresis of its pads.
Instead, this emulator opts to use a simplified digital model, which is enough to simulate regular driving of pins, pull-ups, pull-downs, and the delay caused by the pad's input/output synchronisers.

### Limitations

Some areas of the PIO's logic are not fully publicly documented in as thorough detail as the rest, and while most of the time I was able to confirm using actual hardware, some educated assumptions have been used in areas where documentation is particularly lacking, and the functionality is inconvenient to create a hardware test for (I'm looking at you, `OUT_STICKY` and `INLINE_OUT_EN`).
This should not affect functionality in the vast majority of cases.

This package does not (yet) include an assembler.
This means that emulated programs must be created using helper functions to encode each instruction, rather than being generated directly from `.pio` files.

Finally, this package does not come with a GUI, however it would be nice to be able to interact with the features of this package using a GUI in the future.
I have created a repo ([pio-gtk](https://github.com/headblockhead/pio-gtk)) in which I may build a GUI when I have the time.

If you would like to help write an assembler into this package, feel free to fork and create a PR!
If you would like to help build a GUI around this package, I would appreciate design drafts directed at the [pio-gtk](https://github.com/headblockhead/pio-gtk) repository.

## Licensing

This project is licensed under the GNU AGPLv3 licence.
In short, if you distribute software which uses this package, host a publicly accessible service which uses this package, or distribute a modified version of this package itself, you must make all of the source code of your project public, and license it under the AGPLv3 licence.
See [LICENSE.md](LICENSE.md) for the full terms.

If you would like an exemption from any part of this licence, please contact me using the email address listed on [my website](https://edwardh.dev).
