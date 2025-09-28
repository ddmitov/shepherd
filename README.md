
<img align="center" width="100" height="100" src="assets/dog.png">

Shepherd
--------------------------------------------------------------------------------
[![License: GPL v3](https://img.shields.io/badge/License-GPL%20v3-blue.svg)](./LICENSE.md)

Shepherd is a proof-of-concept Linux application starter capable to shut down its payload application after a period of inactivity.  
  
Shepherd monitors the STDOUT and STDERR of the payload application. It assumes that no STDOUT or STDERR data for longer than a predefined time means inactivity. Shepherd shuts down an inactive payload application and exits. This is an easy way to add scale-to-zero capability to almost any application.

## Build

```bash
go build -o shepherd shepherd.go
```

## Run

```bash
./shepherd -check=1 -timeout=60 -command='./TinyLlama-1.1B-Chat-v1.0.F16.llamafile --nobrowser'
```

## [Thanks and Credits](./CREDITS.md)

## Icon

[Akita inu icons are created by Maxim Kulikov - Flaticon](https://www.flaticon.com/free-icons/akita-inu)

## [License](./LICENSE.md)

Shepherd is licensed under the GNU General Public License Version 3.

## Author

[Dimitar D. Mitov](https://www.linkedin.com/in/dimitar-mitov-12388982/), 2025
