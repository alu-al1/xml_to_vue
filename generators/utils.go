package generators

var (
	VueMult       = `{{.Name}}="{{range .Values}} {{.}}"`
	VueDyn        = `:{{.Name}}="{{ .Value}}" `
	VueInlineFunc = `{{.Name}}="() => {{{.Value}}}"`
)
