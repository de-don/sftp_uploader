# sftp_uploader

Upload a screenshot to **your own server** over SFTP and get the link in the clipboard.
A single small binary, handy with [Flameshot](https://github.com/flameshot-org/flameshot)
([flameshot#178](https://github.com/flameshot-org/flameshot/issues/178)).

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/de-don/sftp_uploader/master/install.sh | sh
```

It puts the binary into `~/.local/bin`, checks its SHA-256 and creates
`~/.config/sftp_uploader/config.ini` if there is none. Or build it yourself:

```sh
go install github.com/de-don/sftp_uploader@latest
```

Clipboard tools on Linux: `xclip` (X11) or `wl-clipboard` (Wayland).

## Configure

Edit `~/.config/sftp_uploader/config.ini` (see [config.example.ini](config.example.ini)).
Log in with an SSH key (`key_file`), ssh-agent or a password.
`url_pattern` is the public address of `upload_directory`, with `%s` for the file name.

## Use

```sh
sftp_uploader -r < image.png          # upload from stdin
sftp_uploader                         # upload the image in the clipboard (Linux)
flameshot gui -r | sftp_uploader -r   # take a screenshot and upload it
```

Bind the last command to a hotkey in your desktop settings (use the full path to the binary).

Other flags: `-c path/to/config.ini`, `-version`.

## Upgrading from 1.x

- A `config.ini` next to the binary still works.
- The server key is now checked against `~/.ssh/known_hosts`: it is remembered on the
  first connection, and a changed key is refused.
- File names have a longer random suffix and the right extension (`.jpg`, `.gif`, `.png`).

## License

[MIT](LICENSE)
