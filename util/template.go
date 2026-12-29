package util

import (
	"errors"
	"html/template"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/txlog/server/models"
	"github.com/txlog/server/version"
)

// Text2HTML escapes s and keeps its line breaks and runs of spaces.
func Text2HTML(s string) template.HTML {
	s = template.HTMLEscapeString(s)
	s = strings.ReplaceAll(s, "\n", "<br>")
	s = strings.ReplaceAll(s, " ", "&nbsp;")
	return template.HTML(s)
}

// FormatPercentage formats with two decimals, Brazilian style: 1234.56 → "1.234,56".
func FormatPercentage(percentage float64) string {
	s := strconv.FormatFloat(percentage, 'f', 2, 64)
	integerPart, decimalPart, _ := strings.Cut(s, ".")
	return groupThousands(integerPart) + "," + decimalPart
}

// groupThousands inserts a dot every three digits of a decimal integer string.
func groupThousands(s string) string {
	sign := ""
	if rest, found := strings.CutPrefix(s, "-"); found {
		sign, s = "-", rest
	}

	n := len(s)
	if n <= 3 {
		return sign + s
	}

	var result strings.Builder
	result.Grow(len(sign) + n + n/3)
	result.WriteString(sign)
	for i := range n {
		if (n-i)%3 == 0 && i != 0 {
			result.WriteByte('.')
		}
		result.WriteByte(s[i])
	}
	return result.String()
}

// FormatInteger formats with Brazilian thousand separators: 1234 → "1.234".
func FormatInteger(num int) string {
	return groupThousands(strconv.Itoa(num))
}

// TemplateFuncMap returns the helpers templates/ may call. Tests that render
// templates register it too.
func TemplateFuncMap() template.FuncMap {
	return template.FuncMap{
		"add":              Add,
		"brand":            Brand,
		"derefBool":        DerefBool,
		"dict":             Dict,
		"dnfUser":          DnfUser,
		"formatInteger":    FormatInteger,
		"formatPercentage": FormatPercentage,
		"formatDateTime":   FormatDateTime,
		"formatDate":       FormatDate,
		"hasAction":        HasAction,
		"initial":          Initial,
		"min":              Min,
		"navAttrs":         NavAttrs,
		"pageURL":          PageURL,
		"text2html":        Text2HTML,
		"staleDays":        func() int { return models.StaleAfterDays },
		"timeStatusClass":  TimeStatusClass,
		"version":          Version,
		"versionsEqual":    VersionsEqual,
	}
}

// Dict builds a map from alternating keys and values, so a template can pass
// several values to a partial:
//
//	{{ template "page-header" (dict "title" .title "subtitle" "…") }}
func Dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, errors.New("dict expects an even number of arguments")
	}
	d := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, errors.New("dict keys must be strings")
		}
		d[key] = values[i+1]
	}
	return d, nil
}

// NavAttrs renders the class and aria-current attributes of a navigation link,
// highlighting it when it points at the current page or, except for "/", an
// ancestor of it. extra holds classes for one menu and may be empty.
func NavAttrs(currentPath, linkPath, extra string) template.HTMLAttr {
	classes := "flex items-center gap-2 px-3 py-2 rounded-lg transition-all text-sm"
	if extra != "" {
		classes += " " + extra
	}

	active := currentPath == linkPath
	if !active && linkPath != "/" {
		active = strings.HasPrefix(currentPath, linkPath+"/")
	}
	if active {
		return template.HTMLAttr(`class="` + classes + ` font-semibold bg-kumo-brand/10 text-kumo-brand" aria-current="page"`)
	}
	return template.HTMLAttr(`class="` + classes + ` font-medium text-kumo-subtle hover:text-kumo-default hover:bg-kumo-tint"`)
}

func Add(a, b int) int {
	return a + b
}

func Min(a, b int) int {
	return min(a, b)
}

func Version() string {
	return version.Version
}

// DnfUser returns the login in a DNF user such as "Rodrigo Avila <rodrigo.avila>",
// or "Unknown" when DNF recorded none.
func DnfUser(user string) string {
	if user == "" {
		return "Unknown"
	}
	if _, rest, found := strings.Cut(user, "<"); found {
		if inner, _, found := strings.Cut(rest, ">"); found {
			return inner
		}
	}
	return user
}

var brands = []struct{ needle, file string }{
	{"almalinux", "brand-almalinux.svg"},
	{"centos", "brand-centos.svg"},
	{"fedora", "brand-fedora.svg"},
	{"oracle", "brand-oracle.svg"},
	{"red hat", "brand-redhat.svg"},
	{"rocky", "brand-rocky.svg"},
}

// Brand returns the logo for an operating system name.
func Brand(brand string) string {
	lower := strings.ToLower(brand)
	for _, b := range brands {
		if strings.Contains(lower, b.needle) {
			return b.file
		}
	}
	return "brand-linux.svg"
}

// HasAction reports whether a transaction's actions, as DNF history lists them
// (codes such as "I,U,E", see
// https://dnf.readthedocs.io/en/latest/command_ref.html#history-command, or a
// single word), include action.
func HasAction(actions, action string) bool {
	for a := range strings.SplitSeq(actions, ",") {
		a = strings.TrimSpace(a)
		switch a {
		case "I":
			if action == "Install" {
				return true
			}
		case "D":
			if action == "Downgrade" {
				return true
			}
		case "O":
			if action == "Obsolete" {
				return true
			}
		case "U":
			if action == "Upgrade" {
				return true
			}
		case "E":
			if action == "Removed" {
				return true
			}
		case "R":
			if action == "Reinstall" {
				return true
			}
		case "C":
			if action == "Reason Change" {
				return true
			}
		default:
			if a == action {
				return true
			}
		}
	}

	return false
}

func DerefBool(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}

// VersionsEqual compares two versions, ignoring a leading "v".
func VersionsEqual(version1, version2 string) bool {
	return strings.TrimPrefix(version1, "v") == strings.TrimPrefix(version2, "v")
}

// Initial returns the first letter of s in upper case, for avatars.
func Initial(s string) string {
	if s == "" {
		return "?"
	}
	return strings.ToUpper(string([]rune(s)[0]))
}

func FormatDateTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("02/01/2006 15:04:05 MST")
}

func FormatDate(t time.Time) string {
	return t.Format("02/01/2006")
}

// TimeStatusClass colours the status dot of an asset by how long ago it was
// last seen.
func TimeStatusClass(t *time.Time) string {
	if t == nil {
		return "w-2 h-2 rounded-full bg-txlog-coral flex-shrink-0"
	}

	now := time.Now()
	diff := now.Sub(*t)

	if diff < 24*time.Hour {
		return "w-2 h-2 rounded-full bg-txlog-leaf animate-pulse flex-shrink-0"
	} else if diff < models.StaleAfterDays*24*time.Hour {
		return "w-2 h-2 rounded-full bg-txlog-golden flex-shrink-0"
	}
	return "w-2 h-2 rounded-full bg-txlog-coral flex-shrink-0"
}

// PageURL returns the query string of u with page set, so pagination keeps
// the filters of the current page.
func PageURL(u *url.URL, page int) string {
	q := u.Query()
	q.Set("page", strconv.Itoa(page))
	return "?" + q.Encode()
}
