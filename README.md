# Attention

Attention is a minimalist command-line utility designed to help you maintain focus by temporarily blocking distracting websites. It works by modifying the system hosts file to redirect specified domains to the local loopback address.
Inspired by [nolenroyalty/attention-is-all-i-need](https://github.com/nolenroyalty/attention-is-all-i-need), but I do not like python.

## Installation

Ensure the binary has execution permissions and is located in your system path. This tool requires sudo privileges to modify the `/etc/hosts` file.

```bash
$ go build -o attention .
$ chmod +x attention
$ sudo mv attention /usr/local/bin/
```

## Usage

```bash
$ attention -h
COMMAND
  attention

FLAGS
  -b, --block STRING     List of hosts to block
  -u, --unblock STRING   List of hosts to unblock

$ sudo attention -b example.com
```

The command appends specific entries to your `/etc/hosts` file.

```bash
$ cat /etc/hosts
# Static table lookup for hostnames.
# See hosts(5) for details.
127.0.0.1        localhost
::1              localhost

# START example.com
127.0.0.1  example.com
::1    example.com
127.0.0.1  www.example.com
::1    www.example.com
# END example.com
```

