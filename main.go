package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffhelp"
)

type argsT struct {
	// Hosts to block
	blockHosts []string
	// Hosts to unblock
	unblockHosts []string
}

func newFlagSet(name string, args *argsT) *ff.FlagSet {
	fs := ff.NewFlagSet(name)

	fs.StringListVar(&args.blockHosts, 'b', "block", "List of hosts to block")
	fs.StringListVar(&args.unblockHosts, 'u', "unblock", "List of hosts to unblock")

	return fs
}

func addHost(b []byte, host string) []byte {
	var (
		startComment = []byte("# START " + host + "\n")
		endComment   = []byte("# END " + host + "\n")
		start        = bytes.Index(b, startComment)
		end          = bytes.Index(b, endComment)
	)

	if 0 <= start && start < end {
		return b
	}

	b = append(b, startComment...)
	b = append(b, "127.0.0.1\t"+host+"\n"...)
	b = append(b, "::1\t\t"+host+"\n"...)
	b = append(b, "127.0.0.1\twww."+host+"\n"...)
	b = append(b, "::1\t\twww."+host+"\n"...)
	b = append(b, endComment...)

	return b
}

func removeHost(b []byte, host string) []byte {
	var (
		startComment = []byte("# START " + host + "\n")
		endComment   = []byte("# END " + host + "\n")
		start        = bytes.Index(b, startComment)
		end          = bytes.Index(b, endComment)
	)

	if 0 <= start && start < end {
		n := copy(b[start:], b[end+len(endComment):])
		return b[:start+n]
	}

	return b
}

func writeFile(filename string, data []byte) error {
	fi, err := os.Stat(filename)
	if err != nil {
		return fmt.Errorf("stat: %w", err)
	} else if fi.IsDir() {
		return errors.New("file is directory")
	}

	f, err := os.CreateTemp(filepath.Dir(filename), filepath.Base(filename)+".tmp")
	if err != nil {
		return err
	}

	tmpName := f.Name()
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(tmpName)
		}
	}()

	if err := f.Chmod(fi.Mode()); err != nil {
		return err
	}

	{
		if _, err := f.Write(data); err != nil {
			return err
		}
		if err := f.Sync(); err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}

	return os.Rename(tmpName, filename)
}

func run(args *argsT) error {
	const dnsfilename = "/etc/hosts"

	b, err := os.ReadFile(dnsfilename)
	if err != nil {
		return fmt.Errorf("read file /etc/hosts: %w", err)
	}

	nchanges := 0
	for _, host := range args.unblockHosts {
		u, err := url.Parse(host)
		if err != nil {
			return fmt.Errorf("invalid host %q: %v", host, err)
		}
		switch {
		case u.Host != "":
			nchanges++
			b = removeHost(b, u.Host)
		case u.Path != "":
			nchanges++
			b = removeHost(b, u.Path)
		}
	}

	for _, host := range args.blockHosts {
		u, err := url.Parse(host)
		if err != nil {
			return fmt.Errorf("invalid host %q: %v", host, err)
		}
		switch {
		case u.Host != "":
			nchanges++
			b = addHost(b, u.Host)
		case u.Path != "":
			nchanges++
			b = addHost(b, u.Path)
		}
	}

	if nchanges > 0 {
		return writeFile(dnsfilename, b)
	}

	return nil
}

func main() {
	const commandName = "attention"
	var args argsT

	cmd := &ff.Command{
		Name:  commandName,
		Flags: newFlagSet(commandName, &args),
		Exec:  func(context.Context, []string) error { return run(&args) },
	}

	err := cmd.ParseAndRun(context.Background(), os.Args[1:], ff.WithConfigIgnoreUndefinedFlags())
	if err != nil {
		if !errors.Is(err, ff.ErrHelp) {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n\n", err)
		}
		fmt.Fprintf(os.Stderr, "%s\n", ffhelp.Command(cmd))
	}
}
