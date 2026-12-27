package entropy

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gabotechs/dep-tree/internal/graph"
	"github.com/gabotechs/dep-tree/internal/language"
)

//go:embed generated/index.html
var index []byte

const ToReplace = `<script id="__dep_tree_data__" type="application/json">{}</script>`
const ReplacePrefix = `<script id="__dep_tree_data__" type="application/json">`
const ReplaceSuffix = `</script>`

type RenderConfig struct {
	NoOpen        bool
	EnableGui     bool
	RenderPath    string
	LoadCallbacks graph.LoadCallbacks[*language.FileInfo]
}

func Render(files []string, parser graph.NodeParser[*language.FileInfo], cfg RenderConfig) error {
	graph3d, err := makeGraph(files, parser, cfg.LoadCallbacks)
	if err != nil {
		return err
	}
	graph3d.EnableGui = cfg.EnableGui
	marshaled, err := json.Marshal(graph3d)
	if err != nil {
		return err
	}
	replacement := make([]byte, 0, len(ReplacePrefix)+len(marshaled)+len(ReplaceSuffix))
	replacement = append(replacement, ReplacePrefix...)
	replacement = append(replacement, marshaled...)
	replacement = append(replacement, ReplaceSuffix...)
	rendered := bytes.ReplaceAll(index, []byte(ToReplace), replacement)
	var temp string
	if cfg.RenderPath != "" {
		temp = cfg.RenderPath
	} else {
		temp = filepath.Join(os.TempDir(), "index.html")
	}
	err = os.WriteFile(temp, rendered, 0o600)
	if err != nil {
		return err
	}
	if cfg.NoOpen {
		fmt.Println(temp)
		return nil
	} else {
		return openInBrowser(temp)
	}
}
