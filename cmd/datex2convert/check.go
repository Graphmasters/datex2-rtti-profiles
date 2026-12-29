package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v2/profile"
	"github.com/Graphmasters/datex2-rtti-profiles/datex2v3/rtti"
	"github.com/Graphmasters/datex2-rtti-profiles/diag"
)

// codeUnreadable reports an input that is not a document of the profile's DATEX II version at all.
const codeUnreadable diag.Code = "check.unreadable"

// checkProfiles are the profiles -check knows: those of DATEX II v2 and the RTTI profile of v3.7.
func checkProfiles() []string { return append(profile.Names(), rtti.ProfileName) }

// checkArgs reports options that do not go together with -check.
func (o options) checkArgs(set []string) error {
	if !slices.Contains(checkProfiles(), o.check) {
		return fmt.Errorf("-check: unknown profile %q, want one of %s", o.check, strings.Join(checkProfiles(), ", "))
	}
	for _, name := range set {
		switch name {
		case "check", "report", "v":
		default:
			return fmt.Errorf("-%s does not go with -check", name)
		}
	}
	return nil
}

// runCheck checks every input on its own against the profile of -check. It writes the report and a
// verdict for each input, and no document.
func runCheck(o options, stdin io.Reader, stderr io.Writer) int {
	msg := &console{w: stderr}
	rep := &diag.Report{Issues: []diag.Issue{}}
	var verdicts []string
	code := exitOK
	for _, input := range o.inputs {
		name, issues, err := checkInput(input, o.check, stdin)
		if err != nil {
			msg.printf("datex2convert: %v\n", err)
			return exitUsage
		}
		errs := 0
		for _, i := range issues {
			if i.Severity == diag.Error {
				errs++
			}
			if len(o.inputs) > 1 {
				i.Source = name
			}
			rep.Add(i)
		}
		if errs > 0 {
			code = exitFailed
			verdicts = append(verdicts, fmt.Sprintf("%s does not conform to %s", name, o.check))
		} else {
			verdicts = append(verdicts, fmt.Sprintf("%s conforms to %s", name, o.check))
		}
	}
	if err := writeReport(o, rep, stderr); err != nil {
		msg.printf("datex2convert: report: %v\n", err)
		return exitUsage
	}
	for _, v := range verdicts {
		msg.printf("%s\n", v)
	}
	return code
}

// checkInput checks one input and returns its name in messages. The error is about the file, not
// about its content.
func checkInput(input, prof string, stdin io.Reader) (name string, issues []diag.Issue, err error) {
	name, in, err := openInput(input, stdin)
	if err != nil {
		return name, nil, err
	}
	defer func() { err = errors.Join(err, in.Close()) }()

	issues, checkErr := checkDocument(name, prof, in)
	// The decoder only warns about what it can read past, such as an element out of order or an
	// unknown attribute. The schema does not allow that either.
	for i := range issues {
		if issues[i].Severity == diag.Warning {
			issues[i].Severity = diag.Error
		}
	}
	if checkErr != nil {
		issues = append(issues, diag.Issue{Code: codeUnreadable, Severity: diag.Error, Message: checkErr.Error()})
	}
	return name, issues, nil
}

// checkDocument decodes a document of the DATEX II version of the profile and checks it.
func checkDocument(name, prof string, in io.Reader) ([]diag.Issue, error) {
	if prof == rtti.ProfileName {
		payload, issues, err := readV3(name, in)
		if err != nil {
			return issues, err
		}
		return append(issues, rtti.Check(payload)...), nil
	}
	r, err := decompressed(name, in)
	if err != nil {
		return nil, err
	}
	doc, issues, err := datex2v2.DecodeXML(r)
	if err != nil {
		return issues, err
	}
	found, err := profile.Check(doc, prof)
	for _, i := range found {
		i.Path = "d2LogicalModel/" + i.Path // as in the issues of the decoder
		issues = append(issues, i)
	}
	return issues, err
}

// openInput opens an input, "-" being stdin, and returns its name in messages.
func openInput(input string, stdin io.Reader) (string, io.ReadCloser, error) {
	if input == "-" {
		return "stdin", io.NopCloser(stdin), nil
	}
	f, err := os.Open(input) // #nosec G304 -- a file the user names
	return input, f, err
}
