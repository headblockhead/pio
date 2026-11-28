# Delay Observer

This is a simple example of a single rp2040 running a custom 'delay observer' program.
This program measures the amount of delay (in CPU cycles) between writing to a GPIO pin, and reading the updated state of that pin back.

The expected output when input/output synchronisers are enabled (default) is 0b00011111111... (3 leading zeroes: 4 cycles of delay).
When input/output synchronisers are disabled, this program is expected to output 0b011111111... (1 leading 0: 2 cycles of delay).
This is true for hardware rp2040s, and is recreated as part of this emulator.

An example of the output of this program is provided below:

```console
pio/examples/delayObserver$ go run .
Result: 0b00011111111111111111111111111111 (4 total cycles of delay)
```
