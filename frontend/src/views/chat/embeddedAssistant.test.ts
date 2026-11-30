import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { runInNewContext } from 'node:vm'
import test from 'node:test'
import { compileTemplate } from '@vue/compiler-sfc'
import * as vue from 'vue'
import ts from 'typescript'
import { childAgentTaskLookupKey, findChildAgentTask } from '../../composables/useChildAgentTabs'

const source = readFileSync(new URL('./index.vue', import.meta.url), 'utf8')
function block(from: string, to: string) {
  const start = source.indexOf(from)
  const end = source.indexOf(to, start)
  assert.ok(start >= 0 && end > start, `missing boundary: ${from}`)
  return source.slice(start, end)
}
function evaluate(code: string, context: Record<string, any>) {
  return runInNewContext(ts.transpileModule(code, {
    compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.CommonJS },
  }).outputText, context)
}

test('open child tabs resolve status from the current conversation after a steer moves the timeline', () => {
  const provided = new Map()
  const messages = evaluate(block('const messagesList = reactive([]);', 'const workspaceRevision = ') + '\nmessagesList', {
    reactive: vue.reactive, provide: (key: symbol, value: unknown) => provided.set(key, value),
    childAgentTaskLookupKey, findChildAgentTask,
  })
  const lookup = provided.get(childAgentTaskLookupKey)
  assert.equal(typeof lookup, 'function')
  const task = { id: 'worker', sessionId: 'child-session' }
  const original = vue.reactive<{ collaborationStatus?: unknown }>({ collaborationStatus: { tasks: [{ id: 'worker', session_id: 'child-session', status: 'running' }] } })
  messages.push(original)
  assert.equal(lookup(task).status, 'running')
  delete original.collaborationStatus
  messages.push({ collaborationStatus: { tasks: [{ id: 'worker', session_id: 'child-session', status: 'waiting' }] } })
  assert.equal(lookup(task).status, 'waiting')
})

test('the real chat composer forwards host models, selection events and context controls', () => {
  const compiled = compileTemplate({
    source: block('<InputField\n', '</InputField>') + '</InputField>',
    filename: 'index.vue', id: 'embedded-assistant',
  })
  assert.deepEqual(compiled.errors, [])
  const exports: any = {}
  evaluate(compiled.code, { exports, require: () => ({
    ...vue, resolveComponent: (name: string) => name, withCtx: (fn: any) => fn,
  }) })
  const state = vue.reactive({ modelId: 'host-model' })
  const props = evaluate(block('const props = defineProps(', 'const emit = defineEmits(') + '\nprops', {
    defineProps: (definition: any) => Object.fromEntries(Object.entries(definition).map(([key, config]: any) => [key, config.default])),
  })
  assert.equal(props.modelId, '')
  assert.equal(props.initialQuery, '')
  assert.equal(props.hostScope, null)
  const render = () => exports.render({
    ...props, ...state, embeddedMode: true, defaultModelId: 'kb-model',
    focusComposerOnMount: false, isReplying: false, composerLocked: false,
    session_id: 'assistant-session', currentAssistantMessageId: '', steerQueue: [],
    isAgentStreamSession: () => true,
    emit: (event: string, id: string) => { assert.equal(event, 'update:modelId'); state.modelId = id },
    $slots: { 'composer-chips': () => [], 'composer-controls': () => [] },
  }, [])
  const input = render()
  assert.equal(input.props['model-id'], 'host-model')
  assert.equal(input.props['default-model-id'], 'kb-model')
  input.props['onUpdate:modelId']('deepseek')
  assert.equal(state.modelId, 'deepseek')
  assert.equal(render().props['model-id'], 'deepseek')
  assert.equal(typeof input.children.chips, 'function')
  assert.equal(typeof input.children.controls, 'function')
})

test('an embedded conversation ignores host route changes and main chat setup', async () => {
  let routeChanged: any, beforeMount: any
  evaluate(block('watch([() => route.params]', 'const scrollToBottom = '), {
    props: { embeddedMode: true }, route: { params: {} },
    watch: (_: any, callback: any) => { routeChanged = callback },
  })
  // Access to any main-chat state here would throw, exposing scope leakage.
  await routeChanged([{ chatid: 'main-chat' }])
  evaluate(block('onBeforeMount(async () => {', 'onMounted(async () => {'), {
    props: { embeddedMode: true }, onBeforeMount: (callback: any) => { beforeMount = callback },
  })
  await beforeMount()
})

test('embedded initial messages use the host query and leave the main draft untouched', async () => {
  for (const initialQuery of ['', 'assistant question']) {
    let mounted: any
    const sent: any[] = [], history: any[] = []
    const context: any = {
      props: { embeddedMode: true, initialQuery, modelId: 'host-model' },
      onMounted: (callback: any) => { mounted = callback },
      window: { addEventListener() {} }, SESSION_MUTATION_EVENT: 'mutation', handleSessionMutation() {},
      messagesList: [], steerQueue: vue.ref([]), loading: vue.ref(false), isReplying: vue.ref(false),
      scrollLock: vue.ref(false), historyLoading: vue.ref(true), hasMoreHistory: vue.ref(true),
      historyLoadingMore: vue.ref(false), session_id: vue.ref('assistant-session'), limit: vue.ref(20),
      firstQuery: vue.ref('main chat draft'), inputFieldRef: vue.ref({ getComposerModelId: () => 'resolved-host-model' }),
      sendMsg: (...args: any[]) => sent.push(args), getmsgList: (data: any) => history.push(data),
    }
    evaluate(block('onMounted(async () => {', 'const clearData = '), context)
    await mounted()
    assert.equal(context.firstQuery.value, 'main chat draft')
    assert.deepEqual(sent.map(args => Array.from(args)), initialQuery ? [[initialQuery, 'resolved-host-model']] : [])
    assert.equal(history.length, initialQuery ? 0 : 1)
    if (history.length) assert.equal(history[0].session_id, 'assistant-session')
  }
})

test('embedded requests carry the host context and access level to agent-chat', async () => {
  const requests: any[] = []
  let scopes = 0
  const pageContext = { title: 'Current document', knowledge_base_id: 'page-kb' }
  const context: any = {
    props: { embeddedMode: true, agentId: 'builtin-weknora-assistant', kbIds: [], hostScope: () => {
      scopes++
      return { knowledgeBaseIds: ['host-kb'], pageContext, assistantAccess: 'read_only' }
    } },
    workspaceTurnSignals: [], workspaceTurnIntent: '', route: { query: {} },
    workspaceIntentFromPrompt: () => '', workspaceIntent: () => '', composerLocked: vue.ref(false),
    stopStream() {}, prepareForNewOutgoingMessage() {},
    activitySessionId: vue.ref(''), session_id: vue.ref('assistant-session'),
    isReplying: vue.ref(false), loading: vue.ref(false), currentAssistantMessageId: vue.ref(''),
    messagesList: [], userHasScrolledUp: vue.ref(false), scrollToBottom() {},
    pendingSuggestionKnowledgeBaseIds: [], pendingSuggestionAttribution: null,
    startStream: (request: any) => requests.push(request),
  }
  const send = evaluate(block('const sendMsg = ', '// Quietly recover an in-flight IM reply') + '\nsendMsg', context)
  await send('hello', 'deepseek')
  assert.equal(scopes, 1)
  assert.equal(requests[0].session_id, 'assistant-session')
  assert.equal(requests[0].summary_model_id, 'deepseek')
  assert.deepEqual(Array.from(requests[0].knowledge_base_ids), ['host-kb'])
  assert.deepEqual(requests[0].page_context, pageContext)
  assert.equal(requests[0].assistant_access, 'read_only')
  assert.equal(requests[0].url, '/api/v1/agent-chat')
})
