{{ range .Messages }}{{ if .Table -}}
CREATE TABLE `{{ .Table.Name }}` (
{{ definitions . }}
);
{{ end }}{{ end -}}
