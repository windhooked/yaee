# yaee

Inspired by a chat with a lecturer on the space science leg whilst completing M813

Old mechanical calculating machines are just facinating!

As if the world needs another secret cipher machine.

This is work in progress, I take no responsibility 

The aim is as simple as possible, yet easy to understand  

## Simulator

A simulator of the Enigma I, M3 and M4, for the browser (WebAssembly) and the desktop.
It needs Go 1.25 or newer; the drawing is done with [Ebitengine](https://ebitengine.org).

![The simulator as an M4, with rotors, lamps, keyboard, plugboard and a decrypted message](doc/screenshots/simulator.png)

*An M4 set up to decrypt a message from the submarine U-534,
[P1030669](https://enigma.hoerenberg.com/index.php?cat=The%20U534%20messages&page=P1030669).*

On a phone the keyboard and the plugboard share the screen:

<img src="doc/screenshots/simulator-phone.png" width="260" alt="The simulator on a phone, as an Enigma I with the lamp W lit">

    make serve   # build the browser version and open http://localhost:8080
    make run     # desktop version
    make test

`make wasm` writes the browser version to `dist/`, which any web server can host.

- Type on your keyboard or click the keys. Backspace takes back a letter.
- The arrows change the rotors, their start position and their ring setting.
  Click the reflector to change it.
- Click two letters on the plugboard to connect them, and a connected letter to
  take the cable out.
- Changing a setting encodes the whole message again from the start position, so
  you can paste a message first and set up the machine after.

The machine itself is in `src/enigma`, the state and layout of the simulator in
`src/ui`, and the drawing in `cmd/yaee`.

## Signal path

    [keyboard] - [plugboard] - [rotor1] [rotor2] [rotor3] - [reflector]
  
## Links

https://de.wikipedia.org/wiki/Enigma-Walzen#Walzenverdrahtung

https://www.cdvandt.org/enigma_patents.htm

https://enigma.hoerenberg.com/index.php?cat=The%20U534%20messages&page=The%20messages

http://wiki.franklinheath.co.uk/index.php/Enigma/Sample_Messages

## License

[MIT](LICENSE), except for work by others that is included for reference and
stays under the terms of its authors:

- `HunterAdams.c`, by [Hunter Adams](https://vanhunteradams.com/Enigma/Enigma.html)
- the patents, scans, photos, diagrams and spreadsheet in `doc/`, but not the
  screenshots in `doc/screenshots/`

The built simulator contains Ebitengine (Apache 2.0) and the Go fonts (BSD).
