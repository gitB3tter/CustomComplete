package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"testing"
)

var (
	fmtVerbRe        = regexp.MustCompile(`%[sdv%]`)
	tmplActionRe     = regexp.MustCompile(`(?s)\{\{.*?\}\}`)
	tmplTranslateRe  = regexp.MustCompile(`\bT\s+(?:"([^"]+)"|` + "`([^`]+)`" + `)`)
)

func TestCompletenessAndFormatVerbs(t *testing.T) {
	for k, en := range translationsEn {
		if en == "" {
			t.Errorf("en: key %q empty", k)
		}
		de, ok := translationsDe[k]
		if !ok {
			t.Errorf("de: key %q missing", k)
			continue
		}
		if de == "" {
			t.Errorf("de: key %q empty", k)
		}

		VerbsEn := fmtVerbRe.FindAllString(en, -1)
		VerbsDe := fmtVerbRe.FindAllString(de, -1)
		if !slices.Equal(VerbsEn, VerbsDe) {
			t.Errorf("key %q format verbs mismatch: en=%v (%q) vs de=%v (%q)", k, VerbsEn, en, VerbsDe, de)
		}
	}

	for k := range translationsDe {
		if _, ok := translationsEn[k]; !ok {
			t.Errorf("en: key %q missing", k)
		}
	}
}

func TestAllDeclaredKeysTranslated(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "keys.go", nil, 0)
	if err != nil {
		t.Fatalf("parse keys.go: %v", err)
	}

	var count int
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			typIdent, ok := vs.Type.(*ast.Ident)
			if !ok || typIdent.Name != "Key" {
				continue
			}
			for i, val := range vs.Values {
				lit, ok := val.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				raw, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Errorf("unquote %s: %v", vs.Names[i].Name, err)
					continue
				}
				count++
				k := Key(raw)
				if translationsEn[k] == "" {
					t.Errorf("en: declared key %s (%q) missing or empty", vs.Names[i].Name, k)
				}
				if translationsDe[k] == "" {
					t.Errorf("de: declared key %s (%q) missing or empty", vs.Names[i].Name, k)
				}
			}
		}
	}

	if count == 0 {
		t.Fatal("parsed 0 Key constants from keys.go")
	}
}

func TestTemplateTranslationKeysExist(t *testing.T) {
	var checked int
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := filepath.Ext(path)
		if ext != ".html" && ext != ".md" {
			return nil
		}

		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, action := range tmplActionRe.FindAllString(string(src), -1) {
			for _, m := range tmplTranslateRe.FindAllStringSubmatch(action, -1) {
				keyName := m[1]
				if keyName == "" {
					keyName = m[2]
				}
				checked++
				if _, ok := translationsEn[Key(keyName)]; !ok {
					t.Errorf("%s: unknown translation key %q in %s", path, keyName, action)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk templates: %v", err)
	}
	if checked == 0 {
		t.Fatal("checked 0 template translation calls")
	}
}
