import { HelpLink } from '../help/HelpLink'
import type { Words } from '../i18n/words'
import { Dialog } from '../ui'
import { SECTIONS, shortcuts } from './shortcuts'
import { ShortcutKeys } from './ShortcutKeys'

/** Every key there is: what ? opens. As OpenTodo's sheet. */
export function KeySheet({ words, onClose }: { words: Words; onClose: () => void }) {
  return (
    // The first title takes the focus: the question mark beside the dialog's would, with a ring around it.
    <Dialog
      title={words.allKeys}
      words={words}
      onClose={onClose}
      wide
      help={<HelpLink words={words} page="phone" topic={words.allKeys} />}
    >
      <div className="gap-x-10 sm:columns-2">
        {SECTIONS.map((section, i) => (
          <section key={section} className="mb-5 break-inside-avoid">
            <h3
              data-focus={i === 0 ? '' : undefined}
              tabIndex={i === 0 ? -1 : undefined}
              className="mb-1 text-meta font-semibold text-strong outline-none"
            >
              {words.shortcutSections[section]}
            </h3>
            <ul className="divide-y divide-soft">
              {shortcuts
                .filter((s) => s.section === section)
                .map((s) => (
                  <li key={s.id} className="flex min-h-8 items-center justify-between gap-3 py-1 text-body">
                    {words.shortcuts[s.id]}
                    <ShortcutKeys keys={s.keys} words={words} />
                  </li>
                ))}
            </ul>
          </section>
        ))}
      </div>
    </Dialog>
  )
}
