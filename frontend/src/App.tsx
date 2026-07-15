import { useState } from 'react'
import { IngredientPage } from './presentation/pages/IngredientPage'
import { ItemPage } from './presentation/pages/ItemPage'

const TABS = [
  { key: 'ingredients', label: 'Ingredients', Page: IngredientPage },
  { key: 'items', label: 'Items', Page: ItemPage },
] as const

function App() {
  const [tab, setTab] = useState<(typeof TABS)[number]['key']>('ingredients')
  const ActivePage = TABS.find((t) => t.key === tab)!.Page

  return (
    <div className="min-h-dvh bg-bg text-text">
      <header className="border-b border-border bg-surface">
        <div className="mx-auto flex max-w-5xl items-center gap-8 px-6 py-4">
          <div className="flex items-center gap-2.5">
            <svg width="28" height="28" viewBox="0 0 28 28" aria-hidden="true">
              <rect width="28" height="28" rx="7" className="fill-accent" />
              <text x="14" y="19.5" textAnchor="middle" fontSize="14" fontWeight="700" fill="white" fontFamily="var(--font-sans)">
                T
              </text>
            </svg>
            <span className="text-[15px] font-semibold tracking-tight">TableLink</span>
          </div>
          <nav className="flex items-center gap-1">
            {TABS.map((t) => (
              <button
                key={t.key}
                onClick={() => setTab(t.key)}
                className={`rounded-control px-3 py-1.5 text-sm font-medium transition-colors ${
                  tab === t.key
                    ? 'bg-accent-soft text-accent'
                    : 'text-text-muted hover:bg-bg hover:text-text'
                }`}
              >
                {t.label}
              </button>
            ))}
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-5xl px-6 py-8">
        <ActivePage />
      </main>
    </div>
  )
}

export default App
