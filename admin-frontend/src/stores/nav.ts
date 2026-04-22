import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface RecentVisit {
  path: string
  title: string
  icon: string
  timestamp: number
}

const STORAGE_KEY = 'nav_recent_visits'
const MAX_RECENT = 5

function loadRecent(): RecentVisit[] {
  try {
    return JSON.parse(localStorage.getItem(STORAGE_KEY) || '[]')
  } catch {
    return []
  }
}

export const useNavStore = defineStore('nav', () => {
  const recentVisits = ref<RecentVisit[]>(loadRecent())

  function addVisit(path: string, title: string, icon: string) {
    const existing = recentVisits.value.filter((v) => v.path !== path)
    existing.unshift({ path, title, icon, timestamp: Date.now() })
    recentVisits.value = existing.slice(0, MAX_RECENT)
    localStorage.setItem(STORAGE_KEY, JSON.stringify(recentVisits.value))
  }

  return { recentVisits, addVisit }
})
