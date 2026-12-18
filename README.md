# Quicklaunch

Quicklaunch is a keyboard-driven app launcher for macOS 26 and later. It uses
Go and AppKit through [DarwinKit](https://github.com/progrium/darwinkit).

Run `quicklaunch` to show the search panel. Run it again to hide it. The
process stays in memory so the next search opens quickly. Use
`quicklaunch --background` to start it with the panel hidden.

Each search session scans `/Applications`, `/System/Applications` and
`~/Applications`, including one level of subfolders and symlinks. This covers
Utilities, Nix Apps and Home Manager Apps. Quicklaunch works with Spotlight
indexing disabled.

| Key | Action |
| --- | --- |
| ↓, Ctrl+J, Ctrl+N | Next result |
| ↑, Ctrl+K, Ctrl+P | Previous result |
| Ctrl+W | Delete the previous word |
| Return | Open the selected app |
| Escape, Cmd+W | Hide the panel |
| Cmd+Q | Quit Quicklaunch |

## Try it

```sh
nix run github:maxRN/quicklaunch
```

To build from source with Go 1.24 or later and the Xcode Command Line Tools,
run `go build .` and then `./quicklaunch`.

## Start at login with nix-darwin

Add Quicklaunch to your system flake's inputs.

```nix
quicklaunch = {
  url = "github:maxRN/quicklaunch";
  inputs.nixpkgs.follows = "nixpkgs";
};
```

Include `quicklaunch` in your outputs arguments and add both entries to
the `modules` list of your `darwinSystem`.

```nix
quicklaunch.darwinModules.default
{ services.quicklaunch.enable = true; }
```

The module installs the executable and starts it hidden as a user LaunchAgent.
It leaves your Spotlight settings and keyboard shortcuts alone.

## Bind Cmd+Space with AeroSpace

Disable the Spotlight shortcut in System Settings → Keyboard → Keyboard
Shortcuts → Spotlight. If you already manage AeroSpace through nix-darwin,
add this module to the same list.

```nix
({ config, lib, ... }: {
  services.aerospace.settings.mode.main.binding.cmd-space =
    "exec-and-forget ${lib.getExe config.services.quicklaunch.package}";
})
```

Apply the changes with your usual `darwin-rebuild switch`.
