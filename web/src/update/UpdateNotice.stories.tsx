import type { Meta, StoryObj } from '@storybook/react-vite'
import { it as words } from '../i18n/words'
import { TabBar } from '../app/Menu'
import { AppContext } from '../app/useApp'
import { pretend } from '../app/testServer'
import { UpdateNoticeView } from './UpdateNotice'

const meta: Meta = { title: 'App/New version', parameters: { layout: 'fullscreen' } }
export default meta

const nothing = () => {}

/** In the corner on a computer, above the bar on a phone. */
export const Ready: StoryObj = {
  render: () => (
    <div className="group/app relative h-60 translate-0 bg-canvas">
      <UpdateNoticeView words={words} shown onReload={nothing} onClose={nothing} />
      <AppContext value={pretend(words)}>
        <TabBar page="today" />
      </AppContext>
    </div>
  ),
}
