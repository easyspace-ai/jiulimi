// Package g holds process-wide helpers used by tools (resource cleanup).
package g

import "lginx/pkg/common"

// Cleaner 资源清理器，支持注册多个清理函数，在退出前统一执行
var Cleaner = common.NewResourceCleaner()
