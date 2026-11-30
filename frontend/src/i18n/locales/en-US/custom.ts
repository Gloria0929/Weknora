// Local product wording and workspace features layered over upstream locales.
import { workspaceEnUS } from '../../workspace'

export default {
  "menu": {
    "folderSectionTitle": "Projects",
    "folderSortMode": "Sort projects by",
    "folderSortRecent": "Recently updated",
    "folderSortManual": "Manual order",
    "moveFolderUp": "Move up",
    "moveFolderDown": "Move down",
    "createFolder": "New folder",
    "renameFolder": "Rename folder",
    "deleteFolder": "Delete folder",
    "deleteFolderConfirmTitle": "Delete this folder?",
    "deleteFolderConfirmBody": "Delete “{folder}”? Its conversations will move to Unfiled and will not be deleted.",
    "folderNamePlaceholder": "Folder name",
    "emptyFolder": "No tasks at the moment",
    "removeFromFolder": "Remove from folder",
    "moveToProject": "Move to project",
    "newProject": "New project",
    "newChatInFolder": "New conversation in this folder"
  },
  "knowledgeBase": {
    "documentCount": "{count} documents",
    "folderTree": {
      "folderCardCount": "{count} documents"
    }
  },
  "settings": {
    "sandbox": {
      "templateLoadHint": "Refresh after connecting. Create the standard template if missing; rebuild it after changing DNS.",
      "templateStepHint": "Select a ready template to continue. Create the standard template if missing, and rebuild after changing DNS.",
      "cubeApiKeyOptional": "Required when cluster authentication is enabled; leave empty only for an unauthenticated cluster",
      "terminalIdleDisconnect": "Terminal idle disconnect (s)",
      "terminalIdleDisconnectHelp": "Disconnect an idle terminal so the sandbox can pause on its TTL. Keyboard input and PTY output count as activity. Default 900 seconds; range 60 seconds to 24 hours."
    }
  },
  "knowledgeEditor": {
    "wikiBrowser": {
      "renameFolder": "Rename the Project",
      "fixAssistantTitle": "Wiki Smart Fix Assistant",
      "fixStartError": "Failed to start fix assistant",
      "issueFixPromptSingle": "Please fix the issue (ID: {id}) on page [[{slug}]].",
      "issueFixPromptAutoStart": "Please fix the following issues on page [[{slug}]]:"
    },
    "advanced": {
      "multimodal": {
        "imageAttrsOcrOnUnobserved": "Run OCR when image-attribute observation fails",
        "imageAttrsOcrOnUnobservedDesc": "When the model fails to observe the image attributes correctly, OCR runs by default so body text is never lost; turn off to skip. (A small vision model such as 4B, or custom image-instruction prompts that conflict with the system prompt, can cause the observation to fail; 8B and above rarely fail, so leaving this on is recommended)"
      }
    }
  },
  "system": {
    "globalSettings": {
      "bulkApply": {
        "confirmBody": "Overwrite the storage quota of every existing workspace to {value} GB. Workspaces whose quota was tuned manually by operations will also be overwritten. Continue?",
        "success": "Updated storage quota for {count} workspaces to {gb} GB"
      }
    }
  },
  "agentEditor": {
    "desc": {
      "maxTokensAgent": "Maximum tokens generated in each reasoning round, including tool-call JSON. Default is 4096 without a sandbox, or 24576 when a sandbox can write or edit files. A custom value is saved as entered and is not changed later."
    }
  },
  "integrations": {
    "mcpserver": {
      "snippet": {
        "httpTitle": "Cursor / VS Code / Claude Desktop",
        "httpDesc": "Clients that speak Streamable HTTP take this mcpServers block as is.",
        "stdioTitle": "stdio-only clients",
        "stdioDesc": "Bridged through mcp-remote; requires Node.js on the client machine."
      }
    }
  },
  workspace: workspaceEnUS
}
