package weblinking

import (
	"customcomplete/internal/mediatypes"
	"net/url"

	"golang.org/x/text/language"
)

func AllAlternates(target url.URL, langTags []language.Tag, types ...mediatypes.Type) Links {
	return AlternatesFor(New(Alternate, target), language.Und, mediatypes.Type{}, langTags, types...)
}

func Alternates(target url.URL, curLang language.Tag, curType mediatypes.Type, langTags []language.Tag, types ...mediatypes.Type) Links {
	return AlternatesFor(New(Alternate, target), curLang, curType, langTags, types...)
}

func AlternatesFor(base Link, curLang language.Tag, curType mediatypes.Type, langTags []language.Tag, types ...mediatypes.Type) Links {
	base.rel = Alternate
	var links Links
	for _, langTag := range langTags {
		if langTag != curLang {
			links = append(links, base.WithLang(langTag))
		}
	}
	for _, mediaType := range types {
		if mediaType != curType {
			links = append(links, base.WithType(mediaType))
		}
	}
	return links
}
