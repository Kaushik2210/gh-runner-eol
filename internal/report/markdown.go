package report

import (
	"fmt"
	"io"
	"strings"
)

// Escape dynamic text so it cannot split a table row or become markup.
var markdownText = strings.NewReplacer(
	"&", "&amp;", "<", "&lt;", ">", "&gt;", "|", "&#124;",
	"\\", "&#92;", "`", "&#96;", "[", "&#91;", "]", "&#93;",
	"*", "&#42;", "_", "&#95;", "~", "&#126;", "\r", " ", "\n", " ",
)

// WriteMarkdown renders an audit or scan as GitHub-flavored Markdown.
func WriteMarkdown(w io.Writer, r *Report) error {
	var out strings.Builder
	title := "runner-eol " + r.Command
	if r.Scope != "" {
		title += " " + r.Scope
	}
	fmt.Fprintf(&out, "### %s\n\n", markdownText.Replace(title))

	s := r.Summary
	if r.Command != "scan" {
		fmt.Fprintf(&out, "%d runners: %d overdue, %d warning, %d healthy, %d unknown.\n\n",
			s.Runners, s.Overdue, s.Warning, s.Healthy, s.Unknown)
	}
	if r.Command == "scan" || r.ScanPath != "" || s.PinnedTotal > 0 {
		fmt.Fprintf(&out, "%d pinned refs: %d overdue, %d warning, %d floating.\n\n",
			s.PinnedTotal, s.PinnedOverdue, s.PinnedWarning, s.PinnedFloating)
	}

	if len(r.Groups) > 0 {
		out.WriteString("#### Runners by version\n\n| Version | Count | Online | Status | Details |\n| --- | ---: | ---: | --- | --- |\n")
		for _, group := range r.Groups {
			version := "v" + group.Version
			if group.Version == "" {
				version = "(no version reported)"
			}
			details := Describe(group.Assessment)
			if group.RegistrationBlocked {
				details += "; registration blocked"
			}
			fmt.Fprintf(&out, "| %s | %d | %d | %s | %s |\n",
				markdownText.Replace(version), group.Count, group.Online,
				markdownText.Replace(group.Status.Label()), markdownText.Replace(details))
		}
		out.WriteByte('\n')
	}

	if len(r.Pinned) > 0 {
		out.WriteString("#### Pinned references\n\n| Location | Reference | Status | Details |\n| --- | --- | --- | --- |\n")
		for _, pin := range r.Pinned {
			status, details := "PINNED", "EOL schedule not checked"
			switch {
			case pin.Floating:
				status, details = "FLOAT", "Always newest; not reproducible"
			case pin.Assessment != nil:
				status, details = pin.Assessment.Status.Label(), Describe(*pin.Assessment)
			}
			fmt.Fprintf(&out, "| %s:%d | %s | %s | %s |\n", markdownText.Replace(pin.Path),
				pin.Line, markdownText.Replace(pin.Match), markdownText.Replace(status), markdownText.Replace(details))
		}
		out.WriteByte('\n')
	}

	if len(r.Errors) > 0 {
		out.WriteString("#### Warnings\n\n")
		for _, warning := range r.Errors {
			fmt.Fprintf(&out, "- %s\n", markdownText.Replace(warning))
		}
	}
	_, err := io.WriteString(w, out.String())
	return err
}
