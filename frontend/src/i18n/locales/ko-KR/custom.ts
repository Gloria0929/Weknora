// Local product wording and workspace features layered over upstream locales.
import { workspaceEnUS } from '../../workspace'

export default {
  "integrations": {
    "mcpserver": {
      "snippet": {
        "httpTitle": "Cursor / VS Code / Claude Desktop",
        "httpDesc": "Streamable HTTP를 지원하는 클라이언트는 이 mcpServers 블록을 그대로 사용합니다.",
        "stdioTitle": "stdio 전용 클라이언트",
        "stdioDesc": "mcp-remote로 연결하며 클라이언트에 Node.js가 필요합니다."
      }
    }
  },
  "agentEditor": {
    "desc": {
      "maxTokensAgent": "각 추론 라운드에서 생성할 최대 토큰 수(도구 호출 JSON 포함). 「기본값」은 샌드박스 없으면 4096, 파일 쓰기/편집이 가능하면 24576입니다. 「사용자 지정」은 입력한 값을 그대로 저장합니다."
    }
  },
  "system": {
    "globalSettings": {
      "bulkApply": {
        "confirmBody": "모든 기존 워크스페이스의 저장 용량을 {value} GB로 덮어씁니다. 운영팀이 개별로 조정한 워크스페이스의 용량도 함께 덮어쓰여집니다. 계속하시겠습니까?",
        "success": "{count}개 워크스페이스의 저장 용량을 {gb} GB로 갱신했습니다"
      }
    }
  },
  "knowledgeEditor": {
    "advanced": {
      "multimodal": {
        "imageAttrsOcrOnUnobserved": "이미지 속성 관찰에 실패해도 OCR 실행",
        "imageAttrsOcrOnUnobservedDesc": "모델이 이미지 속성을 올바르게 관찰하지 못하면 본문 텍스트 손실을 막기 위해 기본적으로 OCR을 실행합니다. 끄면 건너뜁니다. (4B 등 소형 비전 모델을 쓰거나, 사용자 지정 이미지 지시문이 시스템 프롬프트와 충돌할 때 관찰에 실패할 수 있습니다. 8B 이상은 실패 가능성이 낮아 끄지 않는 것을 권장합니다)"
      }
    },
    "wikiBrowser": {
      "fixAssistantTitle": "Wiki 스마트 수정 도우미",
      "fixStartError": "수정 도우미 시작 실패",
      "issueFixPromptSingle": "페이지 [[{slug}]] 의 문제(ID: {id})를 수정해 주세요.",
      "issueFixPromptAutoStart": "페이지 [[{slug}]] 의 다음 문제들을 수정해 주세요:"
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
      "emptyFolder": "현재 작업이 없습니다"
    }
  },
  "menu": {
    "folderSectionTitle": "프로젝트",
    "folderSortMode": "프로젝트 정렬 기준",
    "folderSortRecent": "최근 업데이트순",
    "folderSortManual": "수동 정렬",
    "moveFolderUp": "위로 이동",
    "moveFolderDown": "아래로 이동",
    "createFolder": "새 폴더",
    "renameFolder": "프로젝트 이름 바꾸기",
    "deleteFolder": "폴더 삭제",
    "deleteFolderConfirmTitle": "폴더를 삭제할까요?",
    "deleteFolderConfirmBody": "“{folder}” 폴더를 삭제할까요? 폴더 안의 대화는 미분류로 이동하며 대화 자체는 삭제되지 않습니다.",
    "folderNamePlaceholder": "폴더 이름",
    "emptyFolder": "대화 메뉴에서 세션을 정리할 수 있습니다",
    "removeFromFolder": "폴더에서 이동",
    "moveToProject": "프로젝트로 이동",
    "newProject": "새 프로젝트",
    "newChatInFolder": "이 폴더에서 새 대화 만들기"
  },
  workspace: workspaceEnUS
}
