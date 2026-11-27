import type { KeyboardEvent } from 'react'

// ProfileTabId names a profile section; ProfileTab is one entry of a
// page's tab array. Grow the union as new sections are added.
export type ProfileTabId = 'posts'

export type ProfileTab = {
  id: ProfileTabId
  label: string
}

type ProfileTabsProps = {
  tabs: ProfileTab[]
  activeTab: ProfileTabId
  onSelect: (id: ProfileTabId) => void
}

// ProfileTabs is the underlined section switcher shared by the
// signed-in profile and the public /@username profile. The active tab
// carries the brand underline over the hairline, the inactive ones sit
// quiet in muted ink, and the keyboard follows the ARIA tabs pattern:
// arrow keys cycle and the focused tab is also the selected one.
export default function ProfileTabs({ tabs, activeTab, onSelect }: ProfileTabsProps) {
  function handleTablistKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (tabs.length < 2) return

    const currentIndex = tabs.findIndex((tab) => tab.id === activeTab)

    let nextIndex = -1

    if (event.key === 'ArrowRight') {
      nextIndex = (currentIndex + 1) % tabs.length
    }

    if (event.key === 'ArrowLeft') {
      nextIndex = (currentIndex - 1 + tabs.length) % tabs.length
    }

    if (nextIndex === -1 || nextIndex === currentIndex) return

    const nextTab = tabs[nextIndex]

    event.preventDefault()
    onSelect(nextTab.id)
    document.getElementById(`profile-tab-${nextTab.id}`)?.focus()
  }

  return (
    <div className="mt-6 border-b border-border">
      <div
        role="tablist"
        aria-label="Profile sections"
        className="flex gap-6"
        onKeyDown={handleTablistKeyDown}
      >
        {tabs.map((tab) => {
          const active = tab.id === activeTab

          return (
            <button
              key={tab.id}
              type="button"
              role="tab"
              id={`profile-tab-${tab.id}`}
              aria-selected={active}
              aria-controls={`profile-panel-${tab.id}`}
              tabIndex={active ? 0 : -1}
              onClick={() => onSelect(tab.id)}
              className={`-mb-px cursor-pointer border-b-2 px-1 pb-3 pt-2 text-sm font-semibold outline-none transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background ${
                active
                  ? 'border-primary text-foreground'
                  : 'border-transparent text-muted-foreground hover:text-foreground'
              }`}
            >
              {tab.label}
            </button>
          )
        })}
      </div>
    </div>
  )
}
