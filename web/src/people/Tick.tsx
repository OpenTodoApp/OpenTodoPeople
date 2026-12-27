import { Icon } from '../ui'

/** The round box of something that can be done. */
export function Tick({ done, label, onTick }: { done: boolean; label: string; onTick: () => void }) {
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={done}
      aria-label={label}
      onClick={onTick}
      className={`relative mt-0.5 grid size-[1.125rem] shrink-0 cursor-pointer place-items-center rounded-full border transition-colors after:absolute after:-inset-3 ${done ? 'border-accent bg-accent text-on-accent' : 'border-strong text-transparent hover:border-accent hover:text-accent'}`}
    >
      <Icon name="check" size="xs" />
    </button>
  )
}
