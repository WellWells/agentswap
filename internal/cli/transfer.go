package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/WellWells/agentswap/internal/store"
	"github.com/WellWells/agentswap/internal/swap"
	"github.com/WellWells/agentswap/internal/transfer"
	"github.com/WellWells/agentswap/internal/ui"
)

func exportAccounts(e Env, names []string, args []string) error {
	l := e.Lang
	plain := false
	var paths []string
	for _, a := range args {
		switch {
		case a == "--plain":
			plain = true
		case strings.HasPrefix(a, "--"):
			return usageError(l.T("unknownFlag", a))
		default:
			paths = append(paths, a)
		}
	}
	if len(paths) != 1 {
		return usageError(l.T("needsArgs", "export", 1))
	}
	path := paths[0]
	if _, err := os.Lstat(path); err == nil {
		return errors.New(l.T("exportExists", path))
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	bundle := transfer.Bundle{}
	var lines []string
	rotates := false
	for _, name := range names {
		p := providers[name]
		m := e.manager(p)
		r, err := m.S.Load()
		if err != nil {
			return err
		}
		if len(r.Accounts) == 0 {
			continue
		}
		saved, err := m.Snapshots()
		if err != nil {
			return fmt.Errorf("%s: %w", p.display, err)
		}
		for _, s := range saved {
			bundle[name] = append(bundle[name], transfer.Entry{Alias: s.Account.Alias, Snapshot: s.Raw})
			lines = append(lines, l.T("exportedAccount", p.display, label(s.Account)))
		}
		rotates = rotates || (p.rotates && len(saved) > 0)
	}
	if len(lines) == 0 {
		return errors.New(l.T("exportEmpty"))
	}
	var data []byte
	var err error
	if plain {
		ok, err := confirmPlain(e)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(e.Stdout, l.T("importCancelled"))
			return nil
		}
		data, err = transfer.Plain(bundle)
		if err != nil {
			return err
		}
	} else {
		pass, err := newPassphrase(e)
		if err != nil {
			return err
		}
		if data, err = transfer.Seal(bundle, []byte(pass)); err != nil {
			return err
		}
	}
	if err = writeNew(path, data); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New(l.T("exportExists", path))
		}
		return err
	}
	for _, line := range lines {
		fmt.Fprintln(e.Stdout, line)
	}
	fmt.Fprintln(e.Stdout, l.T("exported", len(lines), path))
	if plain {
		fmt.Fprintln(e.Stdout, l.T("plainWritten"))
	} else {
		fmt.Fprintln(e.Stdout, l.T("exportKeep"))
	}
	if rotates {
		fmt.Fprintln(e.Stdout, l.T("exportRotation"))
	}
	return nil
}

func writeNew(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func confirmPlain(e Env) (bool, error) {
	l := e.Lang
	if !e.Interactive || e.Stdin == nil {
		return false, errors.New(l.T("plainNeedsTerminal"))
	}
	in := bufio.NewReader(e.Stdin)
	fmt.Fprint(e.Stdout, l.T("plainWarning"))
	line, _ := in.ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
		return false, nil
	}
	fmt.Fprint(e.Stdout, l.T("plainType"))
	line, _ = in.ReadString('\n')
	return strings.TrimSpace(line) == "plaintext", nil
}

func readSecret(e Env, prompt string) (string, error) {
	if !e.Interactive || e.Secret == nil {
		return "", errors.New(e.Lang.T("passphraseTerminal"))
	}
	fmt.Fprint(e.Stdout, prompt)
	s, err := e.Secret()
	fmt.Fprintln(e.Stdout)
	return s, err
}

func newPassphrase(e Env) (string, error) {
	l := e.Lang
	pass, err := readSecret(e, l.T("passphraseNew", transfer.MinPassphrase))
	if err != nil {
		return "", err
	}
	if utf8.RuneCountInString(pass) < transfer.MinPassphrase {
		return "", errors.New(l.T("passphraseShort", transfer.MinPassphrase))
	}
	again, err := readSecret(e, l.T("passphraseRepeat"))
	if err != nil {
		return "", err
	}
	if pass != again {
		return "", errors.New(l.T("passphraseMismatch"))
	}
	return pass, nil
}

func importAccounts(e Env, names []string, args []string) error {
	l := e.Lang
	if len(args) != 1 {
		return usageError(l.T("needsArgs", "import", 1))
	}
	path := args[0]
	if strings.HasPrefix(path, "--") {
		return usageError(l.T("unknownFlag", path))
	}
	bundle, encrypted, err := readBundle(e, path)
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for _, name := range names {
		wanted[name] = true
	}
	total, failed := 0, 0
	for _, name := range providerOrder {
		entries := bundle[name]
		if !wanted[name] || len(entries) == 0 {
			continue
		}
		p := providers[name]
		m := e.manager(p)
		for i, en := range entries {
			total++
			who := fmt.Sprintf("%s #%d", p.display, i+1)
			email := who
			key := ""
			if id, err := m.P.Identify(en.Snapshot); err == nil {
				email = ui.Clean(id.Email)
				who = email
				key = id.Key
			}
			if en.Alias != "" {
				who = ui.Clean(en.Alias) + " <" + email + ">"
			}
			if key != "" {
				r, err := m.Registry()
				if err != nil {
					return err
				}
				if r.Index(key) >= 0 {
					if !updateSaved(e, p, m, key, en.Snapshot, who) {
						failed++
					}
					continue
				}
			}
			if !adopt(e, m, en.Snapshot, en.Alias, who, email) {
				failed++
			}
		}
	}
	if len(names) > 1 {
		var unknown []string
		for name := range bundle {
			if _, ok := providers[name]; !ok && len(bundle[name]) > 0 {
				unknown = append(unknown, name)
			}
		}
		sort.Strings(unknown)
		for _, name := range unknown {
			fmt.Fprintln(e.Stdout, l.T("importUnknownAgent", len(bundle[name]), ui.Clean(name)))
			total += len(bundle[name])
			failed += len(bundle[name])
		}
	}
	if total == 0 {
		fmt.Fprintln(e.Stdout, l.T("importNone"))
		return nil
	}
	if encrypted {
		fmt.Fprintln(e.Stdout, l.T("importDelete", path))
	} else {
		fmt.Fprintln(e.Stdout, l.T("importPlainDelete", path))
	}
	if failed > 0 {
		return errors.New(l.T("importFileIncomplete", failed))
	}
	return nil
}

func updateSaved(e Env, p provider, m *swap.Manager, key string, raw []byte, who string) bool {
	l := e.Lang
	fail := func(err error) bool {
		fmt.Fprintln(e.Stdout, l.T("importFailed", who, importReason(l, err)))
		return false
	}
	saved, err := m.Snapshot(key)
	same := err == nil && bytes.Equal(saved, raw)
	st, err := m.Status()
	if err != nil {
		return fail(err)
	}
	wiped := !st.LiveOK && errors.Is(st.LiveErr, swap.ErrEmptyLogin) && st.Registry.Active == key
	if same && !wiped {
		fmt.Fprintln(e.Stdout, l.T("importSkipped", who))
		return true
	}
	if st.LiveOK && st.Live.Key == key {
		fmt.Fprintln(e.Stdout, l.T("importUpdateLive", who))
		return true
	}
	i := st.Registry.Index(key)
	if i < 0 {
		return fail(store.ErrNotFound)
	}
	ctx, cancel := context.WithTimeout(context.Background(), usageTimeout)
	defer cancel()
	_, res, err := m.UsageOf(ctx, strconv.Itoa(i+1))
	got, ok := res[key]
	switch {
	case ok && errors.Is(got.Err, swap.ErrUsageLoginExpired):
		if same {
			return fail(got.Err)
		}
		if replaced, ok := replaceSaved(e, m, key, raw, who, fail); !ok || !replaced {
			return ok
		}
		if wiped {
			return restoreLive(e, p, m, key, who, fail)
		}
	case ok && got.Err == nil && err == nil:
		fmt.Fprintln(e.Stdout, l.T("importKeptValid", who))
		if wiped {
			return restoreLive(e, p, m, key, who, fail)
		}
	default:
		reason := err
		if ok && got.Err != nil {
			reason = got.Err
		}
		if reason == nil {
			reason = store.ErrNotFound
		}
		fmt.Fprintln(e.Stdout, l.T("importKeptUnknown", who, shortError(reason)))
	}
	return true
}

func replaceSaved(e Env, m *swap.Manager, key string, raw []byte, who string, fail func(error) bool) (bool, bool) {
	l := e.Lang
	switch err := m.ReplaceDead(key, raw); {
	case errors.Is(err, swap.ErrNotDead):
		fmt.Fprintln(e.Stdout, l.T("importKeptUnknown", who, shortError(err)))
		return false, true
	case errors.Is(err, swap.ErrUnverified):
		fmt.Fprintln(e.Stdout, l.T("importFailed", who, l.T("importUpdateUnverified")))
		return false, false
	case err != nil:
		return false, fail(err)
	}
	fmt.Fprintln(e.Stdout, l.T("importUpdated", who))
	return true, true
}

func restoreLive(e Env, p provider, m *swap.Manager, key, who string, fail func(error) bool) bool {
	r, err := m.S.Load()
	if err != nil {
		return fail(err)
	}
	if err := closeRunning(e, "agentswap "+p.name, p, strconv.Itoa(r.Index(key)+1)); err != nil {
		return fail(err)
	}
	if _, _, err := m.SwitchKey(key); err != nil {
		return fail(err)
	}
	fmt.Fprintln(e.Stdout, e.Lang.T("importRestoredLive", who))
	return true
}

func readBundle(e Env, path string) (transfer.Bundle, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	f, err := transfer.Parse(data)
	if err != nil {
		return nil, false, err
	}
	var pass string
	if f.Encrypted() {
		pass, err = readSecret(e, e.Lang.T("passphraseAsk"))
		if err != nil {
			return nil, true, err
		}
	}
	bundle, err := f.Open([]byte(pass))
	return bundle, f.Encrypted(), err
}

func repairAccount(e Env, p provider, m *swap.Manager, args []string) error {
	if len(args) != 2 {
		return usageError(e.Lang.T("needsArgs", "repair", 2))
	}
	r, err := m.Registry()
	if err != nil {
		return err
	}
	i, err := r.Find(args[0])
	if err != nil {
		return withQuery(args[0], err)
	}
	target := r.Accounts[i]
	bundle, _, err := readBundle(e, args[1])
	if err != nil {
		return err
	}
	var match []byte
	for _, en := range bundle[p.name] {
		if !m.Owns(target.Key, en.Snapshot) {
			continue
		}
		if match != nil {
			return errors.New(e.Lang.T("repairMatch"))
		}
		match = en.Snapshot
	}
	if match == nil {
		return errors.New(e.Lang.T("repairMatch"))
	}
	if err = m.Repair(target.Key, match); err != nil {
		return err
	}
	fmt.Fprintln(e.Stdout, e.Lang.T("repairedAccount", label(target)))
	return nil
}
