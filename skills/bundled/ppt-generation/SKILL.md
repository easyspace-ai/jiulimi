---
name: ppt-generation
description: 从 JSON 企划生成可用的 .pptx（python-pptx），适合 lginx harness
version: 0.2.0
author: lginx (ported from Deer-flow style)
license: MIT
allowed-tools:
  - file_read
  - file_write
  - file_list
  - command
  - present_files
category: productivity
tags:
  - ppt
  - pptx
  - presentation
---

## 何时使用

用户要 **PowerPoint 文件（.pptx）** 时，必须走本技能：**不要**只写对话里的 Markdown 糊弄成「PPT」。

## 纪律（必须遵守）

- **禁止**在尚未完成「写企划 JSON → `command` 跑脚本成功 → 在磁盘上确认 `.pptx` 存在」之前，在对话里写「已经生成」「已有 outputs/xxx.pptx」或单独开 todo 说要去 present。
- 只有 **`command` 返回成功**（且无 Python 报错）后，才允许调用 **`present_files`**；若 `present_files` 报文件不存在，说明上一步未真正生成，回到 `command` 排错（含 `pip install python-pptx`）。

## 依赖

本机需已安装 Python3 与 **python-pptx**（网关所在环境执行一次即可）：

```bash
pip install python-pptx
# 或
python3 -m pip install python-pptx
```

若命令报错 `No module named pptx`，先执行上述安装再重试。

## 工作流程

1. 在 **`workspace/presentation-plan.json`** 写入企划 JSON（UTF-8）。最小结构示例：

```json
{
  "title": "演示标题",
  "subtitle": "副标题可选",
  "slides": [
    {
      "title": "第一章",
      "bullets": ["要点一", "要点二"],
      "notes": "演讲者备注可选"
    }
  ]
}
```

2. 用 **`command`** 运行脚本（路径用系统提示里给你的 **Skill root**；下方 `<SKILL_ROOT>` 表示该目录）：

```bash
python3 "<SKILL_ROOT>/scripts/build_pptx.py" --plan workspace/presentation-plan.json --out outputs/slides.pptx
```

> `command` 的工作目录为线程的 **user-data 根目录**（`workspace/`、`outputs/` 相对此目录）。

3. 成功后调用 **`present_files`**，`filepaths` 包含 `outputs/slides.pptx`（或你使用的输出文件名）。

## 检查清单

- 企划 JSON 合法且 `slides` 非空。
- Python 无报错，`.pptx` 已存在于 `outputs/`。
- 已 `present_files` 让用户能下载。
