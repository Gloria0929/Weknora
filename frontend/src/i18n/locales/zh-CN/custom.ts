// Local product wording and workspace features layered over upstream locales.
import { workspaceZhCN } from '../../workspace'

export default {
  "integrations": {
    "mcpserver": {
      "snippet": {
        "httpTitle": "Cursor / VS Code / Claude Desktop",
        "httpDesc": "支持 Streamable HTTP 的客户端直接写入 mcpServers 配置。",
        "stdioTitle": "仅支持 stdio 的客户端",
        "stdioDesc": "通过 mcp-remote 桥接，需要本地安装 Node.js。"
      }
    }
  },
  "agentEditor": {
    "desc": {
      "maxTokensAgent": "每一轮推理的最大生成 Token（含工具调用 JSON）。选「默认」时，未绑沙箱为 4096，绑了沙箱（可写/改文件）为 24576。选「自定义」后按你填的数保存，不再自动改。"
    }
  },
  "system": {
    "globalSettings": {
      "bulkApply": {
        "confirmBody": "将把所有现有空间的存储配额覆盖为 {value} GB。如有空间被运维单独调整过的配额，也会一并被覆盖。是否继续？",
        "success": "已将 {count} 个空间的存储配额更新为 {gb} GB"
      }
    }
  },
  "knowledgeEditor": {
    "advanced": {
      "multimodal": {
        "imageAttrsOcrOnUnobserved": "图片属性观察失败时仍执行 OCR",
        "imageAttrsOcrOnUnobservedDesc": "当模型未能正确观察到图片属性时，默认仍执行 OCR 兜底，以免漏掉正文文字；关闭则跳过。（采用 4B 等小参数视觉模型，或自定义的图片解析提示词与系统提示词冲突时，可能造成观察失败；8B 及以上模型的失败概率很低，不建议关闭）"
      }
    },
    "wikiBrowser": {
      "fixAssistantTitle": "Wiki 智能修复助手",
      "fixStartError": "启动修复助手失败",
      "issueFixPromptSingle": "请修复页面 [[{slug}]] 上的问题 (ID: {id})。",
      "issueFixPromptAutoStart": "请修复页面 [[{slug}]] 上的以下问题："
    }
  },
  "createChat": {
    "title": "Hi，让我们开始聊天吧，让你的知识触手可及"
  },
  "settings": {
    "sandbox": {
      "templateLoadHint": "连接集群后刷新模板。缺少标准模板时点击创建；更改 DNS 后可在卡片上重建。",
      "templateStepHint": "选择已就绪的模板后继续。缺少标准模板时可点击创建，更改 DNS 后可重建。",
      "cubeApiKeyOptional": "集群启用鉴权时必填；仅未启用鉴权的集群可留空",
      "terminalIdleDisconnect": "终端空闲断开（秒）",
      "terminalIdleDisconnectHelp": "终端没有键盘输入或 PTY 输出时断开，随后按提供商 TTL 暂停。默认 900 秒，范围 60 秒到 24 小时。"
    }
  },
  "menu": {
    "folderSectionTitle": "项目",
    "folderSortMode": "项目排序方式",
    "folderSortRecent": "最近更新",
    "folderSortManual": "手动排序",
    "moveFolderUp": "上移",
    "moveFolderDown": "下移",
    "createFolder": "新建文件夹",
    "renameFolder": "重命名项目",
    "deleteFolder": "删除文件夹",
    "deleteFolderConfirmTitle": "确认删除文件夹？",
    "deleteFolderConfirmBody": "删除“{folder}”文件夹？其中的对话会移回“未收纳”，不会删除对话。",
    "folderNamePlaceholder": "文件夹名称",
    "emptyFolder": "暂无任务",
    "removeFromFolder": "移出文件夹",
    "moveToProject": "移动到项目",
    "newProject": "新项目",
    "newChatInFolder": "在此文件夹中新建对话"
  },
  workspace: workspaceZhCN
}
