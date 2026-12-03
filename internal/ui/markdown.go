package ui

import (
	"bytes"
	"customcomplete/internal/i18n"
	_ "embed"
	"fmt"
	"log"
	"net/url"
	"text/template"

	"golang.org/x/text/language"
)

var (
	//go:embed markdown.md
	templateBaseMarkdown string
	nameBaseMD           = "base.md"
)

func buildBaseTemplatesMarkdown() (map[language.Tag]*template.Template, error) {

	baseTemplates := make(map[language.Tag]*template.Template)
	for _, lang := range i18n.SupportedLanguages {
		basePathRel := (&url.URL{Path: "/"}).JoinPath("docs", "rels")
		funcs := template.FuncMap{
			"T": func(key i18n.Key, args ...any) string {
				return i18n.Translate(lang, key, args...)
			},
			"relURL": func(rel string) string {
				return basePathRel.JoinPath(rel).String()
			},
		}

		template, err := template.New(nameBaseMD).Funcs(funcs).Parse(templateBaseMarkdown)
		if err != nil {
			return nil, err
		}

		baseTemplates[lang] = template
	}
	return baseTemplates, nil
}

func (b *BaseTemplates) WithMarkdown(tmpls ...string) error {
	for lang, template := range b.markdown {
		for _, tmplString := range tmpls {
			if _, err := template.New("").Parse(tmplString); err != nil {
				return err
			}
		}
		b.markdown[lang] = template
	}
	return nil
}

func (baseTemplates *BaseTemplates) BuildMarkdown(templates ...string) (map[language.Tag]*template.Template, error) {

	tmpls := make(map[language.Tag]*template.Template)

	for lang, baseTemplate := range baseTemplates.markdown {
		clone, err := baseTemplate.Clone()
		if err != nil {
			return nil, err
		}

		for _, template := range templates {
			clone, err = clone.New("").Parse(template)
			if err != nil {
				return nil, err
			}
		}

		tmpls[lang] = clone
	}

	return tmpls, nil
}

func BufferMarkdown(tmpl *template.Template, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, nameBaseMD, data); err != nil {
		log.Printf("template error: %v", err)
		return nil, fmt.Errorf(`cant buffer markdown template "%s": %w`, nameBaseMD, err)
	}
	return buf.Bytes(), nil
}

func (b *BaseTemplates) prebakeMarkdown(templates []string, data map[language.Tag]any) (Prebaked, error) {
	tmpls, err := b.BuildMarkdown(templates...)
	if err != nil {
		return nil, err
	}
	out := make(map[language.Tag][]byte, len(tmpls))
	for lang, tmpl := range tmpls {
		buf, err := BufferMarkdown(tmpl, data[lang])
		if err != nil {
			return nil, err
		}
		out[lang] = buf
	}
	return out, nil
}
