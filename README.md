# Callback Front Screen Editor

Change what sits behind the clock on the Commodore Callback 8020's front screen. Use your own picture, or just turn off the circuit board lines.

- Use any picture: move, zoom, brighten, invert, or force dark areas to black
- Fade or remove the circuit lines and the unlit clock segments
- Pick any text color
- Preview it with an estimate of how the phone's screen shows color
- Put Commodore's original screen back with one click

It is one file. There is nothing to install, on the PC or the phone.

## Use it

1. On the phone, open Settings > Developer tools. Turn on Developer mode and remote connection, and set a password.
2. Put the phone and PC on the same Wi-Fi.
3. Run the editor. It opens in your web browser.
   - **Windows:** double-click the `.exe`. Windows may warn that the publisher is unknown, because the app is not signed.
   - **Linux and Steam Deck (Desktop Mode):** right-click the file, choose Properties > Permissions, allow it to run, then double-click it.
4. Design your screen, connect with the phone's IP address and password, and press **Send to phone**.

The app quits by itself when you close its browser page.

## What it does to the phone

It does not use root or change any system files. It copies the front screen's files into `~/.local/share/callback-front`, edits that copy, and changes one user setting to point at it:

    /desktop/lipstick-jolla-home/aux_display_view

To undo it by hand, log in over SSH as `defaultuser` and run:

    dconf reset /desktop/lipstick-jolla-home/aux_display_view

After a firmware update, connect again. The editor tells you if Commodore's files changed, and sending your design again rebuilds it from the new ones. If the new files are too different to edit safely, the editor stops and changes nothing.

Your password is kept in memory only. The editor remembers each phone's SSH fingerprint and warns you if it changes.

## Build

    go build .

Commodore's and Jolla's screen files are proprietary and are not included here. The clock font, VFD Nova, is marked public domain by its [source](https://www.fontspace.com/vfd-nova-font-f99475).

This is an unofficial project. It is not made or endorsed by Commodore or Jolla.
