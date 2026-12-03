package texts

import (
	"context"
	"customcomplete/internal/catalog"
	"customcomplete/internal/errs"
	"customcomplete/internal/httpath"
	"customcomplete/internal/i18n"
	"customcomplete/internal/mediatypes"
	"customcomplete/internal/meta"
	"customcomplete/internal/schema"
	"customcomplete/internal/transport"
	"customcomplete/internal/ui"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"golang.org/x/text/language"
)

var (
	//go:embed status.html
	templateStatusHTML string
	//go:embed partials/status.html
	templateStatusPartialsHTML string
	StatusPathPattern          httpath.PathTemplate = ItemPathPattern.Join("status")
	StatusSchemaPath           httpath.Path         = schemaPath.Join("item", "status")
)

func getStatusTranslation(status catalog.SourceStatus, langTag language.Tag) string {
	var message i18n.Key
	switch status {
	case catalog.StatusPending:
		message = i18n.TextsStatusPending
	case catalog.StatusProcessing:
		message = i18n.TextsStatusProcessing
	case catalog.StatusFailed:
		message = i18n.TextsStatusFailed
	case catalog.StatusComplete:
		message = i18n.TextsStatusComplete
	}
	return i18n.Translate(langTag, message)
}

type StatusSnapshot struct {
	StatusData
	ProgressData
}

type StatusData struct {
	Status  catalog.SourceStatus `json:"status"`
	Message string               `json:"message"`
}

func StatusSchema(langTag language.Tag) schema.Root {
	T := i18n.Func(langTag)

	required := map[string]schema.Schema{
		"status": schema.Schema{Type: schema.String}.
			WithEnum(
				catalog.StatusPending,
				catalog.StatusProcessing,
				catalog.StatusComplete,
				catalog.StatusFailed,
			),
		"message": schema.Schema{Type: schema.String}.
			WithExamples(
				T(i18n.TextsStatusPending),
				T(i18n.TextsStatusProcessing),
				T(i18n.TextsStatusComplete),
				T(i18n.TextsStatusFailed),
			),
	}

	optional := map[string]schema.Schema{
		"progress": schema.New(schema.Integer).
			WithMinimum(0).
			WithMaximum(100),
		"stage": schema.New(schema.String).
			WithExamples(
				T(i18n.ProcessingReadingText),
				T(i18n.ProcessingCounting),
				T(i18n.ProcessingPreparingSuggestions),
				T(i18n.ProcessingSavingSuggestions),
			),
	}

	return schema.NewRoot(StatusSchemaPath, required).
		WithTitle(T(i18n.TextsStatusTitle, T(i18n.DocsSpecsExampleTextName))).
		WithOptional(optional)
}

type ProgressData struct {
	Progress int    `json:"progress"`
	Stage    string `json:"stage"`
}

func newStatusData(Status catalog.SourceStatus, Message string) StatusData {
	return StatusData{
		Status:  Status,
		Message: Message,
	}
}

func (h *handler) initStatus(base *ui.BaseTemplates) (err error) {
	h.statusTemplate, err = base.BuildHTML(templateStatusHTML, templateStatusPartialsHTML)
	return
}

func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	langTag := i18n.LangTagFromContext(ctx)
	T := i18n.Func(langTag)
	metaGet := h.meta.MustGet(StatusPathPattern, langTag)
	escapeParent := metaGet.Escape()

	responseType, proceed := transport.NegotiateOr406(w, r, escapeParent, metaGet.ResponseTypes())
	if !proceed {
		return
	}
	metaGet = metaGet.WithResponseType(responseType)

	docID, doc, proceed := h.getDocOrRespond(w, r, escapeParent)
	if !proceed {
		return
	}
	metaGet = metaGet.WithParams(itemParams(docID))
	itemEscape := metaGet.Escape().WithTitle(string(doc.Name))
	links := metaGet.Links(map[httpath.Pattern][]meta.LinkExpand{
		ItemPathPattern: {{Title: string(doc.Name)}},
	})

	switch responseType {
	case mediatypes.HTML:
		output, err := ui.BufferHTML(h.statusTemplate[langTag], struct {
			Base ui.BaseDataHTML
			itemData
			Status StatusData
			ID     catalog.DocumentID
		}{
			Base: ui.BaseDataHTML{
				Title:           T(i18n.TextsStatusTitle, doc.Name),
				MetaDescription: T(i18n.TextsStatusMetaDescription, doc.Name),
				Lang:            langTag,
				NoIndex:         true,
				Back:            itemEscape,
			},
			itemData: newItemData(doc),
			Status:   newStatusData(doc.Status, getStatusTranslation(doc.Status, langTag)),
			ID:       docID,
		})
		if err != nil {
			transport.InternalError(w, r, err, itemEscape)
			return
		}
		transport.SetHeaders(w.Header(), metaGet.Headers())
		w.Header().Set("Link", links.String())
		transport.Write(ctx, w, output, responseType, http.StatusOK)
		return
	case mediatypes.JSON:
		snapshot := StatusSnapshot{
			StatusData: StatusData{
				Status:  doc.Status,
				Message: getStatusTranslation(doc.Status, langTag),
			},
		}
		if progress, err := h.service.GetDocumentProgressLatest(docID); err == nil {
			snapshot.Progress = progress.Percentage
			snapshot.Stage = T(progress.Message, progress.ArgsMessage...)
		} else if !errs.HasCode(err, errs.CodeNotFound) {
			transport.InternalError(w, r, err, itemEscape)
			return
		}
		body, err := json.Marshal(snapshot)
		if err != nil {
			transport.InternalError(w, r, err, itemEscape)
			return
		}
		transport.SetHeaders(w.Header(), metaGet.Headers())
		w.Header().Set("Link", links.String())
		transport.Write(ctx, w, body, responseType, http.StatusOK)
		return
	case mediatypes.TextEventStream:
		//no more progress events updates
		if doc.Status == catalog.StatusComplete || doc.Status == catalog.StatusFailed {
			transport.SetHeaders(w.Header(), metaGet.Headers())
			w.Header().Set("Link", links.String())
			transport.WriteNoBody(ctx, w, http.StatusNoContent)
			return
		}
	default:
		panic(transport.ErrUnhandledMediaType(responseType))
	}

	updates, latest, hasLatest, unsub, err := h.service.SubscribeDocumentProgress(docID)
	if err != nil {
		transport.InternalError(w, r, err, itemEscape)
		return
	}
	defer unsub()
	rc := http.NewResponseController(w)

	if err := rc.SetWriteDeadline(time.Now().Add(3 * time.Minute)); err != nil {
		transport.InternalError(w, r, err, itemEscape)
		return
	}

	transport.SetHeaders(w.Header(), metaGet.Headers())
	w.Header().Set("Link", links.String())
	w.Header().Set("Content-Type", responseType.String())
	w.Header().Set("Connection", "keep-alive")

	if err := rc.Flush(); err != nil {
		if errors.Is(err, http.ErrNotSupported) {
			return
		}
		transport.InternalError(w, r, fmt.Errorf("error initiating ResponseController for SSE: %w", err), itemEscape)
		return
	}

	buf := make([]byte, 0, 256)
	var lastPercentage int = -1
	var lastState i18n.Key

	anounceProcessingDelayed := doc.Status == catalog.StatusPending
	if !anounceProcessingDelayed {
		buf = append(buf, "data: "...)
		buf = append(buf, getStatusTranslation(catalog.StatusProcessing, langTag)...)
		buf = append(buf, "\n\n"...)
		buf = append(buf, "event: status\ndata: "...)
		buf = append(buf, catalog.StatusProcessing...)
		buf = append(buf, "\n\n"...)
		if _, err := w.Write(buf); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}

	if hasLatest {
		buf = buf[:0]
		buf = append(buf, "event: progress\ndata: "...)
		buf = strconv.AppendInt(buf, int64(latest.Percentage), 10)
		buf = append(buf, "\n\nevent: stage\ndata: "...)
		buf = append(buf, T(latest.Message, latest.ArgsMessage...)...)
		buf = append(buf, "\n\n"...)
		lastPercentage = latest.Percentage
		lastState = latest.Message
		if _, err := w.Write(buf); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
	}

	clientGone := r.Context().Done()
	for {
		select {
		case <-clientGone:
			return
		case latest, ok := <-updates:
			if !ok {
				h.respondWithFinalStatus(ctx, w, rc, docID)
				return
			}

			buf = buf[:0]

			if anounceProcessingDelayed {
				buf = append(buf, "data: "...)
				buf = append(buf, getStatusTranslation(catalog.StatusProcessing, langTag)...)
				buf = append(buf, "\n\n"...)
				buf = append(buf, "event: status\ndata: "...)
				buf = append(buf, catalog.StatusProcessing...)
				buf = append(buf, "\n\n"...)
				anounceProcessingDelayed = false
			}

			if latest.Percentage == 100 {
				if _, err := w.Write(buf); err != nil {
					return
				}
				if err := rc.Flush(); err != nil {
					return
				}
				h.respondWithFinalStatus(ctx, w, rc, docID)
				return
			}

			if latest.Percentage != lastPercentage {
				buf = append(buf, "event: progress\ndata: "...)
				buf = strconv.AppendInt(buf, int64(latest.Percentage), 10)
				buf = append(buf, "\n\n"...)
			}

			if latest.Message != lastState {
				buf = append(buf, "event: stage\ndata: "...)
				buf = append(buf, T(latest.Message, latest.ArgsMessage...)...)
				buf = append(buf, "\n\n"...)
			}

			if _, err := w.Write(buf); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}

			lastPercentage = latest.Percentage
			lastState = latest.Message
		}
	}
}

func (h *handler) statusOptions(w http.ResponseWriter, r *http.Request) {
	metaOptions := h.meta.MustOptions(StatusPathPattern, i18n.LangTagFromContext(r.Context()))
	docID, _, proceed := h.getDocOrRespond(w, r, metaOptions.Escape())
	if !proceed {
		return
	}
	metaOptions = metaOptions.WithParams(itemParams(docID))

	transport.SetHeaders(w.Header(), metaOptions.Headers())
	w.Header().Set("Link", metaOptions.Links().String())
	transport.WriteNoBody(r.Context(), w, http.StatusNoContent)
}

func (h *handler) respondWithFinalStatus(ctx context.Context, w http.ResponseWriter, rc *http.ResponseController, docID catalog.DocumentID) {
	buf := make([]byte, 0, 256)
	doc, err := h.service.GetDocument(docID)
	if err != nil {
		slog.WarnContext(ctx, fmt.Sprintf("failed getting document for final status: %v", err))

		buf = append(buf, "event: status\ndata: "...)
		buf = append(buf, "unknown"...)
		buf = append(buf, "\n\n"...)
		buf = append(buf, "event: done\ndata: "...)
		buf = append(buf, i18n.TranslateFuncFromContext(ctx)(i18n.TextsStatusUnknown)...)
		buf = append(buf, "\n\n"...)
		if _, err := w.Write(buf); err != nil {
			return
		}
		if err := rc.Flush(); err != nil {
			return
		}
		return
	}

	var percentage int64 = 0
	if doc.Status == catalog.StatusComplete {
		percentage = 100
	}

	buf = append(buf, "event: progress\ndata: "...)
	buf = strconv.AppendInt(buf, percentage, 10)
	buf = append(buf, "\n\n"...)

	buf = append(buf, "event: status\ndata: "...)
	buf = append(buf, doc.Status...)
	buf = append(buf, "\n\n"...)
	buf = append(buf, "event: done\ndata: "...)
	buf = append(buf, getStatusTranslation(doc.Status, i18n.LangTagFromContext(ctx))...)
	buf = append(buf, "\n\n"...)

	if _, err := w.Write(buf); err != nil {
		return
	}
	if err := rc.Flush(); err != nil {
		return
	}

}
