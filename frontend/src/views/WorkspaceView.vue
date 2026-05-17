<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import mermaid from 'mermaid'
import 'highlight.js/styles/github.css'
import 'katex/dist/katex.min.css'
import type { AllowDropType, NodeDropType } from 'element-plus/es/components/tree/src/tree.type'

import MarkdownCodeEditor from '../components/MarkdownCodeEditor.vue'
import { uploadAsset, type Asset } from '../api/asset'
import { createFolder, deleteFolder, getFolders, moveFolder, type FolderNode } from '../api/folder'
import {
  createNote,
  deleteNote,
  getBacklinks,
  getNotes,
  searchNotes,
  updateNote,
  type Note,
} from '../api/note'
import { useAuthStore } from '../stores/auth'
import { highlightMarkdownHtml, renderMarkdown } from '../utils/markdown'

const route = useRoute()
const router = useRouter()
const authStore = useAuthStore()

const folders = ref<FolderNode[]>([])
const notes = ref<Note[]>([])
const backlinks = ref<Note[]>([])
const allNotes = ref<Note[]>([])
const selectedFolderId = ref<number | null>(null)
const selectedNoteId = ref<number | null>(null)
const editingFolderId = ref<number | null>(null)
const loadingFolders = ref(false)
const loadingNotes = ref(false)
const loadingBacklinks = ref(false)
const savingNote = ref(false)
const deletingNote = ref(false)
const uploadingAsset = ref(false)
const searching = ref(false)
const backlinkDialogVisible = ref(false)
const searchKeyword = ref('')
const activeHighlightKeyword = ref('')
const highlightInputSnapshot = ref('')
const isSearchMode = ref(false)
const markdownEditorRef = ref<{
  focus: () => void
  getSelectionHead: () => number
  setSelection: (position: number) => void
  replaceRange: (from: number, to: number, text: string) => void
  getValue: () => string
  getScrollTop: () => number
  getScrollHeight: () => number
  getClientHeight: () => number
  setScrollTop: (top: number) => void
  getLineHeight: () => number
  getCursorOverlayTop: () => number
} | null>(null)
const previewContainerRef = ref<HTMLDivElement | null>(null)
const assetInputRef = ref<HTMLInputElement | null>(null)
const wikiSuggestions = ref<Note[]>([])
const showWikiSuggestions = ref(false)
const activeWikiQuery = ref('')
const suppressWikiSuggestions = ref(false)
const activeWikiIndex = ref(0)
const wikiPanelTop = ref(12)
const folderContextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  folderId: null as number | null,
  folderName: '',
})
const scrollSyncSource = ref<'editor' | 'preview' | null>(null)
let mermaidRenderVersion = 0

mermaid.initialize({
  startOnLoad: false,
  securityLevel: 'strict',
  theme: 'default',
})

const noteForm = reactive({
  title: '',
  content: '',
})

const userLabel = computed(() => {
  const token = authStore.token
  return token ? `已登录 · Token 长度 ${token.length}` : '未登录用户'
})

const currentFolderName = computed(() => {
  if (isSearchMode.value) {
    return `搜索结果：${searchKeyword.value}`
  }

  if (!selectedFolderId.value) {
    return '全部笔记'
  }

  const found = findFolderById(folders.value, selectedFolderId.value)
  return found?.name ?? '当前文件夹'
})

const currentNote = computed(() => {
  if (!selectedNoteId.value) {
    return null
  }
  return notes.value.find((note) => note.ID === selectedNoteId.value) ?? null
})

const renderedMarkdown = computed(() =>
  highlightMarkdownHtml(renderMarkdown(noteForm.content), activeHighlightKeyword.value),
)

function handleLogout() {
  authStore.logout()
  router.push('/login')
}

function handleOpenGraph() {
  router.push('/graph')
}

async function handleOpenBacklinks() {
  if (!selectedNoteId.value) {
    ElMessage.warning('请先选择一篇笔记')
    return
  }

  backlinkDialogVisible.value = true
  await loadBacklinks(selectedNoteId.value)
}

async function loadFolders() {
  loadingFolders.value = true
  try {
    const response = await getFolders()
    folders.value = response.data.folders
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '获取文件夹失败')
  } finally {
    loadingFolders.value = false
  }
}

async function loadAllNotes() {
  try {
    const response = await getNotes()
    allNotes.value = response.data.notes
  } catch {
    allNotes.value = []
  }
}

async function loadNotes(folderId: number | null = selectedFolderId.value) {
  isSearchMode.value = false
  loadingNotes.value = true
  try {
    const response = await getNotes(folderId)
    notes.value = response.data.notes

    if (notes.value.length === 0) {
      selectedNoteId.value = null
      backlinks.value = []
      resetEditor()
      return
    }

    const routeNoteId = Number(route.query.noteId)
    const routeSelected = Number.isFinite(routeNoteId)
      ? notes.value.find((note) => note.ID === routeNoteId)
      : null
    if (routeSelected) {
      selectNote(routeSelected)
      await router.replace({ path: '/workspace', query: {} })
      return
    }

    const selected = notes.value.find((note) => note.ID === selectedNoteId.value)
    if (selected) {
      selectNote(selected)
      return
    }

    selectNote(notes.value[0])
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '获取笔记失败')
  } finally {
    loadingNotes.value = false
  }
}

async function loadBacklinks(noteId: number | null) {
  if (!noteId) {
    backlinks.value = []
    return
  }

  loadingBacklinks.value = true
  try {
    const response = await getBacklinks(noteId)
    backlinks.value = response.data.backlinks
  } catch (error: any) {
    backlinks.value = []
    ElMessage.error(error.response?.data?.error ?? '获取回链失败')
  } finally {
    loadingBacklinks.value = false
  }
}

async function handleSearch() {
  const keyword = searchKeyword.value.trim()
  if (!keyword) {
    await handleClearSearch()
    return
  }

  searching.value = true
  loadingNotes.value = true
  try {
    const response = await searchNotes(keyword)
    isSearchMode.value = true
    notes.value = response.data.notes
    activeHighlightKeyword.value = keyword
    highlightInputSnapshot.value = searchKeyword.value

    if (notes.value.length === 0) {
      selectedNoteId.value = null
      backlinks.value = []
      resetEditor()
      return
    }

    selectNote(notes.value[0])
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '搜索笔记失败')
  } finally {
    searching.value = false
    loadingNotes.value = false
  }
}

async function handleClearSearch() {
  searchKeyword.value = ''
  activeHighlightKeyword.value = ''
  highlightInputSnapshot.value = ''
  isSearchMode.value = false
  await loadNotes(selectedFolderId.value)
}

async function selectFolder(folderId: number | null) {
  selectedFolderId.value = folderId
  selectedNoteId.value = null
  backlinks.value = []
  resetEditor()
  await loadNotes(folderId)
}

function selectNote(note: Note) {
  selectedNoteId.value = note.ID
  noteForm.title = note.Title
  noteForm.content = note.Content
  editingFolderId.value = note.FolderID
  hideWikiSuggestions()
}

async function jumpToBacklinkNote(note: Note) {
  backlinkDialogVisible.value = false
  isSearchMode.value = false
  selectedFolderId.value = note.FolderID
  selectedNoteId.value = note.ID
  selectNote(note)
  await loadNotes(note.FolderID)
}

async function handleCreateFolder() {
  await openCreateFolderPrompt(selectedFolderId.value)
}

async function openCreateFolderPrompt(parentId: number | null) {
  try {
    const { value } = await ElMessageBox.prompt('输入文件夹名称', '新建文件夹', {
      confirmButtonText: '创建',
      cancelButtonText: '取消',
      inputPattern: /\S+/,
      inputErrorMessage: '文件夹名称不能为空',
    })

    await createFolder({
      name: value,
      parent_id: parentId,
    })

    ElMessage.success('文件夹创建成功')
    await loadFolders()
  } catch (error: any) {
    if (error === 'cancel' || error === 'close') {
      return
    }
    ElMessage.error(error.response?.data?.error ?? '创建文件夹失败')
  }
}

async function handleCreateChildFolder() {
  const folderId = folderContextMenu.folderId
  if (!folderId) {
    return
  }

  closeFolderContextMenu()
  selectedFolderId.value = folderId
  await openCreateFolderPrompt(folderId)
}

function allowFolderDrop(
  draggingNode: { data: FolderNode },
  dropNode: { data: FolderNode },
  type: AllowDropType,
) {
  if (!draggingNode?.data || !dropNode?.data) {
    return false
  }

  if (draggingNode.data.id === dropNode.data.id) {
    return false
  }

  if (type === 'inner') {
    return true
  }

  return type === 'prev' || type === 'next'
}

async function handleFolderDrop(
  draggingNode: { data: FolderNode },
  dropNode: { data: FolderNode; parent?: { data?: FolderNode } },
  dropType: NodeDropType,
) {
  const draggingFolder = draggingNode.data
  const targetFolder = dropNode.data

  let parentId: number | null = null
  if (dropType === 'inner') {
    parentId = targetFolder.id
  } else {
    parentId = dropNode.parent?.data?.id ?? null
  }

  try {
    await moveFolder(draggingFolder.id, { parent_id: parentId })
    ElMessage.success('文件夹移动成功')

    const shouldFollowCurrentFolder = selectedFolderId.value === draggingFolder.id
    await loadFolders()

    if (shouldFollowCurrentFolder) {
      selectedFolderId.value = parentId
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '移动文件夹失败')
    await loadFolders()
  }
}

function handleCreateNote() {
  selectedNoteId.value = null
  backlinks.value = []
  editingFolderId.value = selectedFolderId.value
  resetEditor()
}

function handleUploadAssetClick() {
  assetInputRef.value?.click()
}

async function handleInsertLink() {
  try {
    const textResult = await ElMessageBox.prompt('输入链接显示文字', '插入超链接', {
      confirmButtonText: '下一步',
      cancelButtonText: '取消',
      inputValue: '链接文字',
      inputPattern: /\S+/,
      inputErrorMessage: '链接文字不能为空',
    })

    const urlResult = await ElMessageBox.prompt('输入网页地址，例如 https://example.com', '插入超链接', {
      confirmButtonText: '插入',
      cancelButtonText: '取消',
      inputPattern: /\S+/,
      inputErrorMessage: '网页地址不能为空',
    })

    const linkText = escapeMarkdownLinkText(textResult.value.trim())
    const linkUrl = escapeMarkdownLinkUrl(normalizeHyperlinkUrl(urlResult.value.trim()))
    insertMarkdownSnippet(`[${linkText}](${linkUrl})`)
    ElMessage.success('超链接已插入')
  } catch (error: any) {
    if (error === 'cancel' || error === 'close') {
      return
    }
    ElMessage.error('插入超链接失败')
  }
}

async function handleAssetFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }

  uploadingAsset.value = true
  try {
    const response = await uploadAsset(file, selectedNoteId.value)
    insertMarkdownSnippet(buildAssetSnippet(response.data.asset))
    ElMessage.success('资源上传成功，已插入笔记')
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '资源上传失败')
  } finally {
    uploadingAsset.value = false
  }
}

function buildAssetSnippet(asset: Asset) {
  const contentType = asset.content_type.toLowerCase()
  const escapedUrl = escapeMarkdownLinkUrl(asset.url)
  const escapedName = escapeMarkdownLinkText(asset.file_name)

  if (contentType.startsWith('image/')) {
    return `![${escapedName}](${escapedUrl})`
  }

  if (contentType.startsWith('audio/')) {
    return `<audio controls src="${escapeHtmlAttribute(asset.url)}"></audio>`
  }

  if (contentType.startsWith('video/')) {
    return `<video controls src="${escapeHtmlAttribute(asset.url)}"></video>`
  }

  return `[文件：${escapedName}](${escapedUrl})`
}

function insertMarkdownSnippet(snippet: string) {
  const editor = markdownEditorRef.value
  const currentContent = editor?.getValue() ?? noteForm.content
  const cursor = editor?.getSelectionHead() ?? currentContent.length
  const needsLeadingBreak = cursor > 0 && currentContent[cursor - 1] !== '\n'
  const needsTrailingBreak = currentContent[cursor] !== '\n'
  const text = `${needsLeadingBreak ? '\n' : ''}${snippet}${needsTrailingBreak ? '\n' : ''}`

  if (editor) {
    editor.replaceRange(cursor, cursor, text)
    editor.focus()
    return
  }

  noteForm.content = `${currentContent.slice(0, cursor)}${text}${currentContent.slice(cursor)}`
}

function normalizeHyperlinkUrl(url: string) {
  if (/^(https?:\/\/|mailto:|\/|#)/i.test(url)) {
    return url
  }

  return `https://${url}`
}

function escapeMarkdownLinkText(text: string) {
  return text.replace(/([\\[\]])/g, '\\$1')
}

function escapeMarkdownLinkUrl(url: string) {
  return url.replace(/\s/g, '%20').replace(/\)/g, '%29')
}

function escapeHtmlAttribute(value: string) {
  return value
    .replace(/&/g, '&amp;')
    .replace(/"/g, '&quot;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
}

function closeFolderContextMenu() {
  folderContextMenu.visible = false
  folderContextMenu.folderId = null
  folderContextMenu.folderName = ''
}

function handleFolderNodeContextMenu(event: MouseEvent, data: FolderNode) {
  event.preventDefault()
  selectedFolderId.value = data.id
  folderContextMenu.visible = true
  folderContextMenu.x = event.clientX
  folderContextMenu.y = event.clientY
  folderContextMenu.folderId = data.id
  folderContextMenu.folderName = data.name
}

async function handleDeleteFolder() {
  const folderId = folderContextMenu.folderId
  if (!folderId) {
    return
  }

  const folderName = folderContextMenu.folderName || currentFolderName.value
  closeFolderContextMenu()

  try {
    await ElMessageBox.confirm(
      `删除文件夹“${folderName}”后无法恢复，是否继续？`,
      '删除文件夹',
      {
        type: 'warning',
        confirmButtonText: '删除',
        cancelButtonText: '取消',
      },
    )
  } catch {
    return
  }

  try {
    await deleteFolder(folderId)
    ElMessage.success('文件夹删除成功')

    if (selectedFolderId.value === folderId) {
      selectedFolderId.value = null
    }

    await loadFolders()
    await loadNotes(selectedFolderId.value)
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '删除文件夹失败')
  }
}

async function handleSaveNote() {
  if (!noteForm.title.trim()) {
    ElMessage.warning('请输入笔记标题')
    return
  }

  savingNote.value = true
  try {
    if (selectedNoteId.value) {
      await updateNote(selectedNoteId.value, {
        title: noteForm.title,
        content: noteForm.content,
        folder_id: editingFolderId.value,
      })
      ElMessage.success('笔记更新成功')
    } else {
      const response = await createNote({
        title: noteForm.title,
        content: noteForm.content,
        folder_id: editingFolderId.value,
      })
      selectedNoteId.value = response.data.note.ID
      editingFolderId.value = response.data.note.FolderID
      ElMessage.success('笔记创建成功')
    }

    await loadAllNotes()
    await loadNotes()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '保存笔记失败')
  } finally {
    savingNote.value = false
  }
}

async function handleDeleteNote() {
  if (!selectedNoteId.value) {
    ElMessage.warning('请先选择要删除的笔记')
    return
  }

  try {
    await ElMessageBox.confirm('删除后无法恢复，是否继续？', '删除笔记', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }

  deletingNote.value = true
  try {
    await deleteNote(selectedNoteId.value)
    ElMessage.success('笔记删除成功')
    selectedNoteId.value = null
    backlinks.value = []
    resetEditor()
    await loadAllNotes()
    await loadNotes()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '删除笔记失败')
  } finally {
    deletingNote.value = false
  }
}

function handleFolderNodeClick(data: FolderNode) {
  void selectFolder(data.id)
}

function resetEditor() {
  noteForm.title = ''
  noteForm.content = ''
  editingFolderId.value = selectedFolderId.value
  hideWikiSuggestions()
}

function findFolderById(tree: FolderNode[], id: number): FolderNode | null {
  for (const folder of tree) {
    if (folder.id === id) {
      return folder
    }
    const child = findFolderById(folder.children, id)
    if (child) {
      return child
    }
  }
  return null
}

async function renderMermaidDiagrams() {
  const preview = previewContainerRef.value
  if (!preview) {
    return
  }

  const nodes = Array.from(preview.querySelectorAll<HTMLElement>('.markdown-mermaid'))
  if (nodes.length === 0) {
    return
  }

  const currentVersion = (mermaidRenderVersion += 1)
  try {
    await mermaid.run({ nodes })
  } catch (error) {
    if (currentVersion === mermaidRenderVersion) {
      console.warn('Mermaid 图表渲染失败', error)
    }
  }
}

function syncPreviewToEditor() {
  if (scrollSyncSource.value === 'preview') {
    return
  }

  const editor = markdownEditorRef.value
  const preview = previewContainerRef.value
  if (!editor || !preview) {
    return
  }

  const editorMax = Math.max(editor.getScrollHeight() - editor.getClientHeight(), 0)
  const previewMax = Math.max(preview.scrollHeight - preview.clientHeight, 0)
  const progress = editorMax === 0 ? 0 : editor.getScrollTop() / editorMax
  const targetTop = previewMax * Math.max(0, Math.min(progress, 1))

  scrollSyncSource.value = 'editor'
  preview.scrollTop = targetTop
  window.setTimeout(() => {
    if (scrollSyncSource.value === 'editor') {
      scrollSyncSource.value = null
    }
  }, 0)
}

function syncEditorToPreview() {
  if (scrollSyncSource.value === 'editor') {
    return
  }

  const editor = markdownEditorRef.value
  const preview = previewContainerRef.value
  if (!editor || !preview) {
    return
  }

  const previewMax = Math.max(preview.scrollHeight - preview.clientHeight, 0)
  const editorMax = Math.max(editor.getScrollHeight() - editor.getClientHeight(), 0)
  const progress = previewMax === 0 ? 0 : preview.scrollTop / previewMax
  const targetTop = editorMax * Math.max(0, Math.min(progress, 1))

  scrollSyncSource.value = 'preview'
  editor.setScrollTop(targetTop)
  window.setTimeout(() => {
    if (scrollSyncSource.value === 'preview') {
      scrollSyncSource.value = null
    }
  }, 0)
}

function updateWikiSuggestions() {
  if (suppressWikiSuggestions.value) {
    hideWikiSuggestions()
    return
  }

  const editor = markdownEditorRef.value
  if (!editor) {
    hideWikiSuggestions()
    return
  }

  const cursor = editor.getSelectionHead()
  const contentBeforeCursor = noteForm.content.slice(0, cursor)
  const match = contentBeforeCursor.match(/\[\[([^\[\]\n\r]*)$/)

  if (!match) {
    hideWikiSuggestions()
    return
  }

  const query = match[1].trim().toLowerCase()
  activeWikiQuery.value = match[1]

  const candidates = allNotes.value.filter((note) => {
    if (selectedNoteId.value && note.ID === selectedNoteId.value) {
      return false
    }
    if (!query) {
      return true
    }
    return note.Title.toLowerCase().includes(query)
  })

  wikiSuggestions.value = candidates.slice(0, 6)
  showWikiSuggestions.value = wikiSuggestions.value.length > 0
  activeWikiIndex.value = 0
  wikiPanelTop.value = editor.getCursorOverlayTop()
}

function hideWikiSuggestions() {
  showWikiSuggestions.value = false
  wikiSuggestions.value = []
  activeWikiQuery.value = ''
  activeWikiIndex.value = 0
}

async function insertWikiLink(note: Note) {
  const editor = markdownEditorRef.value
  if (!editor) {
    return
  }

  const fullContent = editor.getValue()
  const cursor = editor.getSelectionHead()
  const contentBeforeCursor = fullContent.slice(0, cursor)
  const match = contentBeforeCursor.match(/\[\[([^\[\]\n\r]*)$/)
  if (!match) {
    return
  }

  const start = cursor - match[0].length
  const insertedText = `[[${note.Title}]]`
  let replaceTo = cursor
  const trailingText = fullContent.slice(cursor)
  if (trailingText.startsWith(']]')) {
    replaceTo += 2
  } else if (trailingText.startsWith(']')) {
    replaceTo += 1
  }

  suppressWikiSuggestions.value = true
  hideWikiSuggestions()

  editor.replaceRange(start, replaceTo, insertedText)
  await nextTick()
  hideWikiSuggestions()
  editor.focus()
  editor.setSelection(start + insertedText.length)
}

function handleWikiKeyboardShortcut(event: KeyboardEvent) {
  if (!showWikiSuggestions.value || event.key !== 'Escape') {
    return
  }

  event.preventDefault()
  event.stopPropagation()
  handleWikiCommand('Escape')
}

function handleEditorKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    suppressWikiSuggestions.value = true
    hideWikiSuggestions()
  }
}

function handleWikiCommand(_key: 'Escape') {
  if (!showWikiSuggestions.value) {
    return
  }

  suppressWikiSuggestions.value = true
  hideWikiSuggestions()
}

function handleEditorKeyup(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    return
  }
  suppressWikiSuggestions.value = false
  updateWikiSuggestions()
}

watch(selectedNoteId, (noteId) => {
  void loadBacklinks(noteId)
})

watch(searchKeyword, (value) => {
  if (!activeHighlightKeyword.value) {
    return
  }

  if (value !== highlightInputSnapshot.value) {
    activeHighlightKeyword.value = ''
    highlightInputSnapshot.value = ''
  }
})

onMounted(async () => {
  document.addEventListener('click', closeFolderContextMenu)
  document.addEventListener('contextmenu', closeFolderContextMenu)
  document.addEventListener('keydown', handleWikiKeyboardShortcut, true)
  await loadFolders()
  await loadAllNotes()
  if (route.query.noteId) {
    selectedFolderId.value = null
  }
  await loadNotes()
  await nextTick()
  await renderMermaidDiagrams()
  syncPreviewToEditor()
})

watch(
  () => noteForm.content,
  async () => {
    await nextTick()
    await renderMermaidDiagrams()
    syncPreviewToEditor()
  },
)

onBeforeUnmount(() => {
  document.removeEventListener('click', closeFolderContextMenu)
  document.removeEventListener('contextmenu', closeFolderContextMenu)
  document.removeEventListener('keydown', handleWikiKeyboardShortcut, true)
})
</script>

<template>
  <main class="workspace-page">
    <header class="workspace-header">
      <div>
        <p class="eyebrow">Graduate Design Workspace</p>
        <h1>在线 Markdown 笔记系统</h1>
      </div>

      <div class="header-actions">
        <el-input
          v-model="searchKeyword"
          class="search-box"
          clearable
          placeholder="搜索笔记标题或内容"
          @keyup.enter="handleSearch"
          @clear="handleClearSearch"
        />
        <el-button :loading="searching" @click="handleSearch">搜索</el-button>
        <el-tag type="info" effect="plain">{{ userLabel }}</el-tag>
        <el-button type="danger" plain @click="handleLogout">退出登录</el-button>
      </div>
    </header>

    <section class="workspace-grid">
      <aside class="panel side-panel">
        <div class="panel-header">
          <div>
            <h2>文件与笔记</h2>
            <p>当前目录：{{ currentFolderName }}</p>
          </div>
          <div class="panel-actions">
            <el-button type="primary" plain @click="handleCreateFolder">新建文件夹</el-button>
            <el-button type="primary" @click="handleCreateNote">新建笔记</el-button>
          </div>
        </div>

        <div class="panel-body">
          <section class="placeholder-block tree-block">
            <div class="block-header">
              <h3>文件夹树</h3>
              <el-button link type="primary" @click="selectFolder(null)">全部</el-button>
            </div>
            <el-skeleton :loading="loadingFolders" animated>
              <template #template>
                <el-skeleton-item variant="text" style="width: 100%" />
                <el-skeleton-item variant="text" style="width: 80%" />
                <el-skeleton-item variant="text" style="width: 60%" />
              </template>
              <el-empty v-if="folders.length === 0" description="暂无文件夹" />
              <el-tree
                v-else
                :data="folders"
                node-key="id"
                default-expand-all
                draggable
                highlight-current
                :props="{ label: 'name', children: 'children' }"
                :allow-drop="allowFolderDrop"
                @node-click="handleFolderNodeClick"
                @node-contextmenu="handleFolderNodeContextMenu"
                @node-drop="handleFolderDrop"
              />
            </el-skeleton>
          </section>

          <section class="placeholder-block notes-block">
            <div class="block-header">
              <h3>笔记列表</h3>
              <el-button v-if="isSearchMode" link type="primary" @click="handleClearSearch">
                清除搜索
              </el-button>
            </div>
            <el-skeleton :loading="loadingNotes" animated>
              <template #template>
                <el-skeleton-item variant="text" style="width: 100%" />
                <el-skeleton-item variant="text" style="width: 90%" />
                <el-skeleton-item variant="text" style="width: 70%" />
              </template>
              <el-empty v-if="notes.length === 0" description="当前目录暂无笔记" />
              <div v-else class="note-list">
                <button
                  v-for="note in notes"
                  :key="note.ID"
                  class="note-item"
                  :class="{ active: note.ID === selectedNoteId }"
                  type="button"
                  @click="selectNote(note)"
                >
                  <strong>{{ note.Title }}</strong>
                  <span>{{ new Date(note.UpdatedAt).toLocaleString() }}</span>
                </button>
              </div>
            </el-skeleton>
          </section>
        </div>
      </aside>

      <section class="panel editor-panel">
        <div class="panel-header">
          <div>
            <h2>编辑区</h2>
            <p>{{ selectedNoteId ? '编辑当前笔记并保存到后端。' : '新建一篇笔记并保存到当前目录。' }}</p>
          </div>
          <div class="panel-actions">
            <el-button :disabled="!selectedNoteId" :loading="deletingNote" @click="handleDeleteNote">
              删除
            </el-button>
            <el-button :loading="uploadingAsset" @click="handleUploadAssetClick">上传资源</el-button>
            <el-button @click="handleInsertLink">插入链接</el-button>
            <el-button type="primary" :loading="savingNote" @click="handleSaveNote">保存</el-button>
          </div>
        </div>

        <input
          ref="assetInputRef"
          class="hidden-file-input"
          type="file"
          accept="image/*,audio/*,video/*,.pdf,.txt,.md,.csv,.json,.rtf,.doc,.docx,.xls,.xlsx,.ppt,.pptx,.zip,.rar,.7z,.gz"
          @change="handleAssetFileChange"
        />

        <el-form class="editor-content" label-position="top">
          <el-form-item label="笔记标题">
            <el-input v-model="noteForm.title" placeholder="请输入笔记标题" size="large" />
          </el-form-item>

          <el-form-item class="editor-body" label="Markdown 内容">
            <div class="editor-wrapper">
              <div class="editor-surface">
              <MarkdownCodeEditor
                ref="markdownEditorRef"
                v-model="noteForm.content"
                :has-wiki-suggestions="showWikiSuggestions"
                placeholder="在这里输入 Markdown 内容，例如：&#10;# 我的笔记&#10;[[另一篇笔记]]&#10;```go&#10;fmt.Println(&quot;hello&quot;)&#10;```&#10;$$E=mc^2$$"
                @editor-click="updateWikiSuggestions"
                @editor-keyup="handleEditorKeyup"
                @editor-keydown="handleEditorKeydown"
                @editor-scroll="syncPreviewToEditor"
                @wiki-command="handleWikiCommand"
              />
              </div>

              <div v-if="showWikiSuggestions" class="wiki-panel" :style="{ top: `${wikiPanelTop}px` }">
                <div class="wiki-panel-header">
                  <span>双链补全</span>
                  <span>{{ wikiSuggestions.length }} 条</span>
                </div>
                <button
                  v-for="note in wikiSuggestions"
                  :key="note.ID"
                  class="wiki-item"
                  :class="{ active: wikiSuggestions[activeWikiIndex]?.ID === note.ID }"
                  type="button"
                  @mouseenter="activeWikiIndex = wikiSuggestions.findIndex((item) => item.ID === note.ID)"
                  @click="insertWikiLink(note)"
                >
                  <strong>{{ note.Title }}</strong>
                  <span>补全为 [[{{ note.Title }}]]</span>
                </button>
              </div>
              <div v-else class="editor-helper">输入 <code>[[</code> 可触发笔记双链补全</div>
            </div>
          </el-form-item>
        </el-form>
      </section>

      <aside class="panel preview-panel">
        <div class="panel-header">
          <div>
            <h2>预览与关系</h2>
            <p>右侧已经接入 Markdown 实时预览。</p>
          </div>
          <div class="relation-actions">
            <el-button type="success" plain @click="handleOpenGraph">查看图谱</el-button>
            <el-button plain :disabled="!selectedNoteId" @click="handleOpenBacklinks">
              查看回链
            </el-button>
          </div>
        </div>

        <div class="panel-body preview-body">
          <section class="placeholder-block">
            <h3>当前笔记</h3>
            <p v-if="currentNote">
              正在编辑：<strong>{{ currentNote.Title }}</strong>
            </p>
            <p v-else>当前还没有选中笔记。</p>
          </section>

          <section class="placeholder-block markdown-preview">
            <h3>Markdown 预览</h3>
            <div
              v-if="noteForm.content.trim()"
              ref="previewContainerRef"
              class="markdown-body"
              @scroll.passive="syncEditorToPreview"
              v-html="renderedMarkdown"
            />
            <p v-else>暂无内容，开始输入 Markdown 后会在这里实时渲染。</p>
          </section>
        </div>
      </aside>
    </section>

    <el-dialog v-model="backlinkDialogVisible" title="当前笔记回链" width="520px">
      <el-skeleton :loading="loadingBacklinks" animated>
        <template #template>
          <el-skeleton-item variant="text" style="width: 100%" />
          <el-skeleton-item variant="text" style="width: 82%" />
          <el-skeleton-item variant="text" style="width: 64%" />
        </template>

        <p v-if="!selectedNoteId" class="dialog-note">选择一篇笔记后查看谁引用了它。</p>
        <el-empty v-else-if="backlinks.length === 0" description="当前笔记暂无回链" />
        <div v-else class="backlink-list dialog-backlink-list">
          <button
            v-for="note in backlinks"
            :key="note.ID"
            class="backlink-item"
            type="button"
            @click="jumpToBacklinkNote(note)"
          >
            <strong>{{ note.Title }}</strong>
            <span>点击跳转到这篇引用笔记</span>
          </button>
        </div>
      </el-skeleton>
    </el-dialog>

    <div
      v-if="folderContextMenu.visible"
      class="folder-context-menu"
      :style="{ left: `${folderContextMenu.x}px`, top: `${folderContextMenu.y}px` }"
      @click.stop
    >
      <p class="context-title">{{ folderContextMenu.folderName }}</p>
      <button class="context-action" type="button" @click="handleCreateChildFolder">
        新建子文件夹
      </button>
      <button class="context-action danger" type="button" @click="handleDeleteFolder">
        删除文件夹
      </button>
    </div>
  </main>
</template>

<style scoped>
.workspace-page {
  min-height: 100vh;
  padding: 16px 12px;
  background:
    radial-gradient(circle at top, rgba(59, 130, 246, 0.12), transparent 35%),
    linear-gradient(180deg, #f8fafc 0%, #eef2ff 100%);
  color: #0f172a;
}

.workspace-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  margin: 0 0 16px;
}

.eyebrow {
  margin: 0 0 8px;
  font-size: 12px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: #2563eb;
}

.workspace-header h1 {
  margin: 0;
  font-size: clamp(28px, 3vw, 40px);
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.search-box {
  width: 260px;
}

.workspace-grid {
  width: 100%;
  margin: 0;
  display: grid;
  grid-template-columns: minmax(240px, 280px) minmax(420px, 1fr) minmax(420px, 1fr);
  gap: 14px;
  align-items: start;
}

.panel {
  min-height: calc(100vh - 140px);
  padding: 18px;
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.88);
  box-shadow: 0 20px 45px rgba(15, 23, 42, 0.08);
  backdrop-filter: blur(10px);
  display: flex;
  flex-direction: column;
}

.panel-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
}

.panel-header h2 {
  margin: 0;
  font-size: 20px;
  white-space: nowrap;
}

.panel-header p {
  margin: 8px 0 0;
  color: #64748b;
  line-height: 1.6;
}

.panel-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.relation-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.hidden-file-input {
  display: none;
}

.side-panel .panel-header {
  flex-direction: column;
}

.side-panel .panel-actions {
  width: 100%;
  justify-content: flex-start;
}

.panel-body {
  display: flex;
  flex-direction: column;
  gap: 16px;
  flex: 1;
}

.placeholder-block {
  padding: 16px;
  border: 1px dashed #cbd5e1;
  border-radius: 18px;
  background: #f8fafc;
}

.placeholder-block h3 {
  margin: 0 0 12px;
  font-size: 16px;
}

.placeholder-block p {
  margin: 0;
  color: #475569;
  line-height: 1.7;
}

.block-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.tree-block :deep(.el-tree) {
  background: transparent;
}

.tree-block :deep(.el-tree-node__content) {
  border-radius: 10px;
  transition: background-color 0.2s ease, color 0.2s ease;
}

.tree-block :deep(.el-tree-node.is-current > .el-tree-node__content) {
  background: #2563eb;
  color: #ffffff;
}

.tree-block :deep(.el-tree-node.is-current > .el-tree-node__content .el-tree-node__label) {
  color: #ffffff;
}

.tree-block :deep(.el-tree-node.is-current > .el-tree-node__content .el-tree-node__expand-icon) {
  color: #dbeafe;
}

.note-list,
.backlink-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.note-item,
.backlink-item,
.wiki-item {
  width: 100%;
  padding: 12px 14px;
  border: 1px solid #dbeafe;
  border-radius: 14px;
  background: #fff;
  cursor: pointer;
  text-align: left;
  display: flex;
  flex-direction: column;
  gap: 6px;
  transition: 0.2s ease;
}

.note-item:hover,
.note-item.active,
.backlink-item:hover,
.wiki-item:hover,
.wiki-item.active {
  border-color: #3b82f6;
  box-shadow: 0 10px 24px rgba(59, 130, 246, 0.12);
}

.wiki-item.active {
  background: #eff6ff;
}

.note-item strong,
.backlink-item strong,
.wiki-item strong {
  color: #0f172a;
}

.note-item span,
.backlink-item span,
.wiki-item span {
  color: #64748b;
  font-size: 12px;
}

.editor-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
}

.editor-body {
  flex: 1;
}

.editor-wrapper {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  height: 100%;
  min-height: 0;
}

.editor-surface {
  height: min(58vh, 620px);
  min-height: 360px;
}

.editor-helper {
  color: #64748b;
  font-size: 13px;
}

.editor-helper code {
  padding: 2px 6px;
  border-radius: 999px;
  background: #dbeafe;
  color: #1d4ed8;
}

.wiki-panel {
  position: absolute;
  left: 12px;
  right: 12px;
  z-index: 10;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 220px;
  overflow: auto;
  padding: 10px;
  border: 1px solid #bfdbfe;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.96);
  box-shadow: 0 16px 30px rgba(15, 23, 42, 0.12);
}

.wiki-panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 12px;
  color: #64748b;
}

.editor-panel :deep(.el-form),
.editor-panel :deep(.el-form-item:last-child),
.editor-panel :deep(.el-form-item__content) {
  flex: 1;
}

.editor-panel :deep(.markdown-code-editor),
.editor-panel :deep(.cm-editor),
.editor-panel :deep(.cm-scroller) {
  height: 100%;
}

.preview-body {
  justify-content: flex-start;
}

.markdown-preview {
  overflow: hidden;
}

.markdown-body {
  color: #334155;
  line-height: 1.8;
  word-break: break-word;
  height: calc(100vh - 360px);
  min-height: 560px;
  overflow: auto;
  padding-right: 8px;
}

.dialog-backlink-list {
  max-height: 420px;
  overflow: auto;
  padding-right: 4px;
}

.dialog-note {
  margin: 0;
  color: #475569;
}

.markdown-body :deep(img) {
  display: block;
  max-width: 100%;
  height: auto;
  margin: 12px auto;
  border-radius: 10px;
}

.markdown-body :deep(audio) {
  display: block;
  width: 100%;
  margin: 12px 0;
}

.markdown-body :deep(video) {
  display: block;
  width: 100%;
  max-width: 100%;
  max-height: 520px;
  margin: 12px auto;
  border-radius: 10px;
  background: #0f172a;
}

.markdown-body :deep(a) {
  color: #2563eb;
  text-decoration: underline;
  text-underline-offset: 3px;
  font-weight: 600;
}

.markdown-body :deep(a:hover) {
  color: #1d4ed8;
}

.markdown-body :deep(h1),
.markdown-body :deep(h2),
.markdown-body :deep(h3) {
  color: #0f172a;
  margin-top: 1.2em;
  margin-bottom: 0.6em;
}

.markdown-body :deep(p),
.markdown-body :deep(ul),
.markdown-body :deep(ol),
.markdown-body :deep(blockquote) {
  margin: 0 0 1em;
}

.markdown-body :deep(pre) {
  overflow: auto;
  padding: 14px;
  border-radius: 14px;
  background: #334155;
  border: 1px solid #475569;
}

.markdown-body :deep(code) {
  font-family: Consolas, 'Courier New', monospace;
}

.markdown-body :deep(pre code) {
  color: #f8fafc;
}

.markdown-body :deep(.search-highlight) {
  padding: 0 3px;
  border-radius: 4px;
  background: #fde68a;
  color: #713f12;
  box-shadow: inset 0 -1px 0 rgba(180, 83, 9, 0.35);
}

.markdown-body :deep(.markdown-mermaid) {
  display: flex;
  justify-content: center;
  overflow: auto;
  padding: 16px;
  border: 1px solid #cbd5e1;
  border-radius: 14px;
  background: #ffffff;
}

.markdown-body :deep(.markdown-mermaid svg) {
  max-width: 100%;
  height: auto;
}

.markdown-body :deep(.hljs-string),
.markdown-body :deep(.hljs-literal) {
  color: #86efac;
}

.markdown-body :deep(.hljs-number) {
  color: #99f6e4;
}

.markdown-body :deep(.hljs-title),
.markdown-body :deep(.hljs-title.function_),
.markdown-body :deep(.hljs-variable),
.markdown-body :deep(.hljs-variable.language_) {
  color: #bbf7d0;
}

.markdown-body :deep(blockquote) {
  padding-left: 14px;
  border-left: 4px solid #93c5fd;
  color: #475569;
}

.markdown-body :deep(table) {
  width: 100%;
  border-collapse: collapse;
}

.markdown-body :deep(th),
.markdown-body :deep(td) {
  padding: 10px;
  border: 1px solid #cbd5e1;
}

.folder-context-menu {
  position: fixed;
  z-index: 50;
  min-width: 160px;
  padding: 10px;
  border: 1px solid #dbeafe;
  border-radius: 14px;
  background: rgba(255, 255, 255, 0.98);
  box-shadow: 0 18px 36px rgba(15, 23, 42, 0.16);
}

.context-title {
  margin: 0 0 8px;
  font-size: 12px;
  color: #64748b;
}

.context-action {
  width: 100%;
  padding: 10px 12px;
  border: none;
  border-radius: 10px;
  background: #f8fafc;
  cursor: pointer;
  text-align: left;
  color: #0f172a;
  transition: 0.2s ease;
}

.context-action:hover {
  background: #eff6ff;
}

.context-action.danger {
  color: #dc2626;
}

.context-action.danger:hover {
  background: #fef2f2;
}

@media (max-width: 1280px) {
  .workspace-grid {
    grid-template-columns: minmax(240px, 280px) minmax(0, 1fr);
  }

  .preview-panel {
    grid-column: 1 / -1;
    min-height: auto;
  }

  .markdown-body {
    height: 620px;
  }
}

@media (max-width: 900px) {
  .workspace-page {
    padding: 16px;
  }

  .workspace-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .header-actions {
    width: 100%;
    flex-wrap: wrap;
  }

  .search-box {
    width: 100%;
  }

  .workspace-grid {
    grid-template-columns: 1fr;
  }

  .panel {
    min-height: auto;
  }

  .editor-surface,
  .markdown-body {
    height: 420px;
    min-height: 420px;
  }
}
</style>
