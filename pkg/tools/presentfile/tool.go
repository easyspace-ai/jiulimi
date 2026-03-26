package presentfile

import (
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
)

// GetTools returns the Deer-compatible present_files tool.
func GetTools() ([]tool.BaseTool, error) {
	t, err := utils.InferTool("present_files", `Expose output files to the user (preview/download in UI). Use after writing deliverables under the thread outputs folder. Do not use for workspace scratch or internal reads. Only paths inside outputs are allowed. Parameter: filepaths (array).`, PresentFiles)
	if err != nil {
		return nil, err
	}
	return []tool.BaseTool{t}, nil
}
