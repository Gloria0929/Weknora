// Local product wording and workspace features layered over upstream locales.
import { workspaceEnUS } from '../../workspace'

export default {
  "menu": {
    "folderSectionTitle": "プロジェクト",
    "folderSortMode": "プロジェクトの並び順",
    "folderSortRecent": "更新が新しい順",
    "folderSortManual": "手動並び替え",
    "moveFolderUp": "上へ移動",
    "moveFolderDown": "下へ移動",
    "createFolder": "新しいフォルダー",
    "renameFolder": "プロジェクトの名前を変更",
    "deleteFolder": "フォルダーを削除",
    "deleteFolderConfirmTitle": "フォルダーを削除しますか？",
    "deleteFolderConfirmBody": "「{folder}」を削除しますか？中の会話は未整理に戻り、会話自体は削除されません。",
    "folderNamePlaceholder": "フォルダー名",
    "emptyFolder": "現在タスクはありません",
    "removeFromFolder": "フォルダーから移動",
    "moveToProject": "プロジェクトに移動",
    "newProject": "新しいプロジェクト",
    "newChatInFolder": "このフォルダーに会話を作成"
  },
  "settings": {
    "sandbox": {
      "templateLoadHint": "Refresh after connecting. Create the standard template if missing; rebuild it after changing DNS.",
      "templateStepHint": "Select a ready template to continue. Create the standard template if missing, and rebuild after changing DNS.",
      "terminalIdleDisconnect": "Terminal idle disconnect (s)",
      "terminalIdleDisconnectHelp": "Disconnect an idle terminal so the sandbox can pause on its TTL. Keyboard input and PTY output count as activity. Default 900 seconds; range 60 seconds to 24 hours."
    }
  },
  "knowledgeEditor": {
    "wikiBrowser": {
      "fixAssistantTitle": "Wikiスマート修正アシスタント",
      "fixStartError": "修正アシスタントの起動に失敗しました",
      "issueFixPromptSingle": "ページ [[{slug}]] の問題（ID: {id}）を修正してください。",
      "issueFixPromptAutoStart": "ページ [[{slug}]] の次の問題を修正してください:"
    },
    "advanced": {
      "multimodal": {
        "imageAttrsOcrOnUnobserved": "画像属性の観察に失敗した場合も OCR を実行",
        "imageAttrsOcrOnUnobservedDesc": "モデルが画像属性を正しく観察できなかった場合、本文テキストを逃さないようデフォルトで OCR を実行します。オフにするとスキップします。（4B など小規模な視覚モデルを使う場合や、カスタムの画像指示がシステムプロンプトと衝突する場合に観察が失敗することがあります。8B 以上は失敗の可能性が低く、オフは推奨しません）"
      }
    }
  },
  "system": {
    "globalSettings": {
      "bulkApply": {
        "confirmBody": "既存のすべてのワークスペースのストレージクォータを{value}GBに上書きします。運用担当者が個別に調整したワークスペースも上書きされます。続行しますか？",
        "success": "{count}件のワークスペースのストレージクォータを{gb}GBに更新しました"
      }
    }
  },
  "agentEditor": {
    "desc": {
      "maxTokensAgent": "推論の各ラウンドで生成される最大トークン数（ツール呼び出しのJSONを含む）。デフォルトは、サンドボックスなしの場合4096、サンドボックスがファイルの書き込みや編集を行える場合は24576です。カスタム値は入力したとおりに保存され、以降変更されません。"
    }
  },
  "integrations": {
    "mcpserver": {
      "snippet": {
        "httpTitle": "Cursor / VS Code / Claude Desktop",
        "httpDesc": "Streamable HTTP 対応クライアントはこの mcpServers 設定をそのまま使えます。",
        "stdioTitle": "stdio のみ対応のクライアント",
        "stdioDesc": "mcp-remote 経由で接続します。クライアント側に Node.js が必要です。"
      }
    }
  },
  workspace: workspaceEnUS
}
