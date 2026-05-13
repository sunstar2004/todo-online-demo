<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'

type Todo = {
  id: number
  text: string
  done: boolean
}

type ImageItem = {
  id: number
  url: string
}

const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

const todos = ref<Todo[]>([])
const images = ref<ImageItem[]>([])
const selectedImage = ref<ImageItem | null>(null)
const newTodoText = ref('')
const loading = ref(false)
const errorMessage = ref('')

const unfinishedCount = computed(() => todos.value.filter(todo => !todo.done).length)

function api(path: string) {
  return `${API_BASE_URL.replace(/\/$/, '')}${path}`
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(api(path), {
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers || {}),
    },
    ...options,
  })

  if (!res.ok) {
    throw new Error(`Request failed: ${res.status}`)
  }

  return res.json()
}

async function loadTodos() {
  todos.value = await request<Todo[]>('/api/todos')
}

async function loadImages() {
  images.value = await request<ImageItem[]>('/api/images')
  pickRandomImage()
}

function pickRandomImage() {
  if (images.value.length === 0) return
  const index = Math.floor(Math.random() * images.value.length)
  selectedImage.value = images.value[index]
}

async function addTodo() {
  const text = newTodoText.value.trim()
  if (!text) return

  const todo = await request<Todo>('/api/todos', {
    method: 'POST',
    body: JSON.stringify({ text }),
  })

  todos.value.push(todo)
  newTodoText.value = ''
}

async function toggleTodo(todo: Todo) {
  const updated = await request<Todo>(`/api/todos/${todo.id}/toggle`, {
    method: 'PATCH',
  })

  const target = todos.value.find(item => item.id === todo.id)
  if (target) {
    target.done = updated.done
  }
}

async function deleteTodo(todo: Todo) {
  await request<{ message: string }>(`/api/todos/${todo.id}`, {
    method: 'DELETE',
  })

  todos.value = todos.value.filter(item => item.id !== todo.id)
}

onMounted(async () => {
  loading.value = true
  errorMessage.value = ''

  try {
    await Promise.all([loadTodos(), loadImages()])
  } catch (error) {
    console.error(error)
    errorMessage.value = '加载失败。请检查 Go 后端是否正在运行，或检查 VITE_API_BASE_URL。'
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <main class="page">
    <section class="card hero">
      <div>
        <p class="eyebrow">Vite + Vue + TS + Go</p>
        <h1>TodoList 公网上线练习</h1>
        <p class="subtitle">
          当前还有 <strong>{{ unfinishedCount }}</strong> 项未完成。
        </p>
      </div>

      <button class="secondary" @click="pickRandomImage">
        换一张图
      </button>
    </section>

    <section v-if="selectedImage" class="image-card">
      <img :src="selectedImage.url" alt="random todo cover" />
    </section>

    <section class="card">
      <form class="todo-form" @submit.prevent="addTodo">
        <input
          v-model="newTodoText"
          placeholder="输入一个 todo，例如：部署前端到 Cloudflare Pages"
        />
        <button type="submit">添加</button>
      </form>

      <p v-if="loading" class="hint">加载中...</p>
      <p v-if="errorMessage" class="error">{{ errorMessage }}</p>

      <ul class="todo-list">
        <li v-for="todo in todos" :key="todo.id" class="todo-item">
          <label>
            <input
              type="checkbox"
              :checked="todo.done"
              @change="toggleTodo(todo)"
            />
            <span :class="{ done: todo.done }">{{ todo.text }}</span>
          </label>

          <button class="danger" @click="deleteTodo(todo)">
            删除
          </button>
        </li>
      </ul>
    </section>
  </main>
</template>