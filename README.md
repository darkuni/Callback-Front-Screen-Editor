# Callback Front Screen Editor

Change what sits behind the clock on the Commodore Callback 8020's front screen. Use your own picture, or just turn off the circuit board lines.

- Use any picture: move, zoom, brighten, invert, or force dark areas to black
- Fade or remove the circuit lines and the unlit clock segments
- Pick any text color
- Preview it with an estimate of how the phone's screen shows color
- Load the phone's current picture and settings back into the editor, or save the picture to your PC
- Undo your last change, or revert to Commodore's original screen, with one click

It is one file. There is nothing to install, on the PC or the phone.

**[Download the latest version](https://github.com/darkuni/Callback-Front-Screen-Editor/releases/latest)** for Windows, Linux / Steam Deck or Mac.

## Read this first

**Use this at your own risk.** This is an unofficial tool, provided as is, with no warranty of any kind. You are responsible for what you do with your phone.

- **It could stop working at any time.** It depends on how the phone's software works today, and Commodore or Jolla can change that without notice.
- **An OS update or factory reset will remove your image.** Expect to send it again afterward, and keep a copy of your picture on your PC.
- **Developer mode is required.** It turns on remote access (SSH) to your phone. Use a strong password, only connect on a network you trust, and turn remote connection back off when you are done. Your design stays.

## Set up the phone (once)

1. Open **Settings > Developer tools**.
2. Turn on **Developer mode** and accept the warning. The phone may need to be online to finish.
3. Turn on **Remote connection**. This enables SSH.
4. Set a password and save it.
5. Note the phone's Wi-Fi IP address, shown on the same page.

## Use it

1. Put the phone and PC on the same Wi-Fi.
2. Run the editor. It opens in your web browser.
   - **Windows:** double-click the `.exe`. Windows may warn that the publisher is unknown, because the app is not signed.
   - **Mac (macOS 11 or later):** open the `.dmg` and drag the app to Applications. The app is not signed with an Apple certificate, so macOS blocks it the first time. Try to open it once, then go to System Settings > Privacy & Security and choose **Open Anyway**. If macOS asks to let it find devices on your local network, allow it, or it cannot reach the phone.
   - **Linux and Steam Deck (Desktop Mode):** right-click the file, choose Properties > Permissions, allow it to run, then double-click it.
3. Design your screen, connect with the phone's IP address and password, and press **Send to phone**.

When you are done, press **Quit** at the top right, or just close the browser tab. The app shuts down a few seconds later.

## What it does to the phone

It does not use root or change any system files. It copies the front screen's files into `~/.local/share/callback-front`, edits that copy, and changes one user setting to point at it:

    /desktop/lipstick-jolla-home/aux_display_view

To undo it by hand, log in over SSH as `defaultuser` and run:

    dconf reset /desktop/lipstick-jolla-home/aux_display_view

After an OS update, send your design again so it is rebuilt from the phone's new files. If an old design is still in place, the editor tells you when it is out of date. If the new files are too different to edit safely, the editor stops and changes nothing.

Your password is kept in memory only. The editor remembers each phone's SSH fingerprint and warns you if it changes.

## Build

    go build .

Commodore's and Jolla's screen files are proprietary and are not included here. The clock font, VFD Nova, is marked public domain by its [source](https://www.fontspace.com/vfd-nova-font-f99475).

This is an unofficial project. It is not made or endorsed by Commodore or Jolla.
