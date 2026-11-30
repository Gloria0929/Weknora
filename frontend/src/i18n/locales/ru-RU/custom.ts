// Local product wording and workspace features layered over upstream locales.
import { workspaceEnUS } from '../../workspace'

export default {
  "integrations": {
    "mcpserver": {
      "snippet": {
        "httpTitle": "Cursor / VS Code / Claude Desktop",
        "httpDesc": "Клиенты с поддержкой Streamable HTTP принимают этот блок mcpServers как есть.",
        "stdioTitle": "Клиенты только со stdio",
        "stdioDesc": "Через мост mcp-remote; на машине клиента нужен Node.js."
      }
    }
  },
  "agentEditor": {
    "desc": {
      "maxTokensAgent": "Максимум токенов за один раунд рассуждения, включая JSON вызовов инструментов. «По умолчанию»: 4096 без песочницы, 24576 с записью/правкой файлов. «Своё» сохраняет введённое число и больше не меняется."
    }
  },
  "system": {
    "globalSettings": {
      "bulkApply": {
        "confirmBody": "Перезаписать квоту хранилища всех существующих пространств значением {value} ГБ. Пространства, чью квоту вручную правили эксплуатация, также будут перезаписаны. Продолжить?",
        "success": "Обновлена квота хранилища у {count} пространств: {gb} ГБ"
      }
    }
  },
  "knowledgeEditor": {
    "advanced": {
      "multimodal": {
        "imageAttrsOcrOnUnobserved": "Запускать OCR при сбое наблюдения атрибутов изображения",
        "imageAttrsOcrOnUnobservedDesc": "Если модель не смогла корректно наблюдать атрибуты изображения, OCR по умолчанию всё равно выполняется, чтобы не потерять текст; выключите, чтобы пропустить. (Небольшая визуальная модель вроде 4B или пользовательские инструкции к изображениям, конфликтующие с системным промптом, могут привести к сбою наблюдения; модели 8B и выше ошибаются редко, поэтому отключать не рекомендуется)"
      }
    },
    "wikiBrowser": {
      "fixAssistantTitle": "Wiki Умный помощник исправления",
      "fixStartError": "Не удалось запустить помощник исправления",
      "issueFixPromptSingle": "Пожалуйста, исправьте проблему (ID: {id}) на странице [[{slug}]].",
      "issueFixPromptAutoStart": "Пожалуйста, исправьте следующие проблемы на странице [[{slug}]]:"
    }
  },
  "settings": {
    "sandbox": {
      "templateLoadHint": "Refresh after connecting. Create the standard template if missing; rebuild it after changing DNS.",
      "templateStepHint": "Select a ready template to continue. Create the standard template if missing, and rebuild after changing DNS.",
      "terminalIdleDisconnect": "Terminal idle disconnect (s)",
      "terminalIdleDisconnectHelp": "Disconnect an idle terminal so the sandbox can pause on its TTL. Keyboard input and PTY output count as activity. Default 900 seconds; range 60 seconds to 24 hours."
    }
  },
  "knowledgeBase": {
    "folderTree": {
      "emptyFolder": "Нет задач"
    }
  },
  "menu": {
    "folderSectionTitle": "Проекты",
    "folderSortMode": "Сортировка проектов",
    "folderSortRecent": "Сначала недавние",
    "folderSortManual": "Ручной порядок",
    "moveFolderUp": "Переместить выше",
    "moveFolderDown": "Переместить ниже",
    "createFolder": "Новая папка",
    "renameFolder": "Переименовать проект",
    "deleteFolder": "Удалить папку",
    "deleteFolderConfirmTitle": "Удалить папку?",
    "deleteFolderConfirmBody": "Удалить папку «{folder}»? Диалоги из неё будут перемещены в раздел без папки, сами диалоги останутся.",
    "folderNamePlaceholder": "Название папки",
    "emptyFolder": "Нет задач",
    "removeFromFolder": "Убрать из папки",
    "moveToProject": "Переместить в проект",
    "newProject": "Новый проект",
    "newChatInFolder": "Новый диалог в этой папке"
  },
  workspace: workspaceEnUS
}
