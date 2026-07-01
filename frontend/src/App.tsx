import { Activity, Radio, ShieldCheck, Wifi } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import type { ComponentType } from 'react'

type GroupCardState = {
  groupName: string
  data: unknown
  topic?: string
  messageCount: number
  lastSeen: string
}

const backendBaseUrl = import.meta.env.VITE_BACKEND_BASE_URL ?? 'http://localhost:8080'
const backendWsUrl = new URL('/ws', toWebSocketBase(backendBaseUrl)).toString()

function toWebSocketBase(baseUrl: string) {
  const url = new URL(baseUrl)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  url.pathname = ''
  url.search = ''
  url.hash = ''
  return url.toString()
}

export default function App() {
  const [status, setStatus] = useState<'connecting' | 'connected' | 'disconnected'>('connecting')
  const [groups, setGroups] = useState<GroupCardState[]>([])

  useEffect(() => {
    const socket = new WebSocket(backendWsUrl)

    socket.onopen = () => setStatus('connected')
    socket.onclose = () => setStatus('disconnected')
    socket.onerror = () => setStatus('disconnected')
    socket.onmessage = event => {
      const parsed = JSON.parse(event.data) as GroupCardState[]
      setGroups(parsed)
    }

    return () => socket.close()
  }, [])

  const badge = useMemo(() => {
    const map = {
      connecting: 'border-amber-400/40 text-amber-200 bg-amber-400/10',
      connected: 'border-emerald-400/40 text-emerald-200 bg-emerald-400/10',
      disconnected: 'border-rose-400/40 text-rose-200 bg-rose-400/10',
    }
    return map[status]
  }, [status])

  const groupCards = useMemo(
    () =>
      [...groups].sort((a, b) => {
        const left = new Date(a.lastSeen).getTime()
        const right = new Date(b.lastSeen).getTime()
        return right - left
      }),
    [groups],
  )

  const totalMessages = useMemo(
    () => groupCards.reduce((sum, group) => sum + group.messageCount, 0),
    [groupCards],
  )

  return (
    <main className="min-h-screen bg-[radial-gradient(circle_at_top,_rgba(34,211,238,0.18),_transparent_32%),linear-gradient(180deg,#020617_0%,#08111f_50%,#020617_100%)] text-slate-100">
      <section className="mx-auto flex min-h-screen w-full max-w-6xl flex-col gap-8 px-6 py-10 lg:px-10">
        <header className="grid gap-6 lg:grid-cols-[1.4fr_0.8fr] lg:items-end">
          <div className="space-y-4">
            <div className="inline-flex items-center gap-2 rounded-full border border-cyan-400/20 bg-cyan-400/10 px-3 py-1 text-xs font-medium text-cyan-100">
              <Radio className="h-4 w-4" />
              MQTT to WebSocket bridge
            </div>
            <h1 className="max-w-3xl text-4xl font-semibold tracking-tight text-white sm:text-5xl">
              Live node telemetry, broadcast to the browser in one page.
            </h1>
            <p className="max-w-2xl text-sm leading-6 text-slate-300 sm:text-base">
              This dashboard listens to the Go backend WebSocket stream and shows messages accepted from MQTT nodes.
            </p>
          </div>

          <div className="rounded-2xl border border-white/10 bg-white/5 p-5 shadow-2xl shadow-cyan-950/20 backdrop-blur">
            <div className="flex items-center justify-between gap-4">
              <div>
                <p className="text-xs uppercase tracking-[0.28em] text-slate-400">Connection</p>
                <p className="mt-1 text-lg font-medium text-white">{backendWsUrl}</p>
              </div>
              <div className={`rounded-full border px-3 py-1 text-xs font-semibold uppercase tracking-wide ${badge}`}>
                {status}
              </div>
            </div>
          </div>
        </header>

        <section className="grid gap-4 md:grid-cols-3">
          <Card icon={Wifi} title="Transport" value="WebSocket" detail="Browser receives accepted payloads live" />
          <Card icon={ShieldCheck} title="Validation" value="Group passcode" detail="Backend checks group and passcode before broadcast" />
          <Card
            icon={Activity}
            title="Live groups"
            value={`${groupCards.length} tracked`}
            detail={`${totalMessages} total payloads seen in this session`}
          />
        </section>

        <section className="grid gap-6 xl:grid-cols-[1.35fr_1fr]">
          <div className="rounded-3xl border border-white/10 bg-white/5 p-6 backdrop-blur">
            <div className="flex items-center justify-between gap-4">
              <div>
                <h2 className="text-lg font-semibold text-white">Tracked groups</h2>
                <p className="mt-1 text-sm text-slate-400">Each card updates as soon as a payload arrives.</p>
              </div>
              <span className="rounded-full border border-cyan-400/20 bg-cyan-400/10 px-3 py-1 text-xs font-medium text-cyan-100">
                live view
              </span>
            </div>

            <div className="mt-5 grid gap-4 md:grid-cols-2">
              {groupCards.length === 0 ? (
                <div className="md:col-span-2 rounded-2xl border border-dashed border-white/10 bg-slate-950/50 p-6 text-sm text-slate-400">
                  Waiting for MQTT messages. Once a group publishes, its card will appear here and keep updating.
                </div>
              ) : (
                groupCards.map(group => <GroupCard key={group.groupName} group={group} />)
              )}
            </div>
          </div>
        </section>

        <section className="rounded-3xl border border-white/10 bg-white/5 p-6 backdrop-blur">
          <h2 className="text-lg font-semibold text-white">Expected payload</h2>
          <pre className="mt-4 overflow-x-auto rounded-2xl bg-slate-950/80 p-4 text-sm text-cyan-100">
{`{
  "groupName": "greenhouse-a",
  "passcode": "123456",
  "data": {
    "temperature": 24.8,
    "humidity": 61.2
  }
}`}
          </pre>
        </section>
      </section>
    </main>
  )
}

function GroupCard({ group }: { group: GroupCardState }) {
  const fields = extractFields(group.data)

  return (
    <article
      className="rounded-2xl border border-cyan-400/15 bg-slate-950/60 p-4 shadow-lg shadow-cyan-950/10 transition-all duration-300 hover:-translate-y-0.5 hover:border-cyan-300/30"
    >
      <div className="flex items-start justify-between gap-4">
        <div>
          <h3 className="text-base font-semibold text-white">{group.groupName}</h3>
          <p className="mt-1 text-xs text-slate-400">{group.messageCount} payloads received</p>
        </div>
        <span className="rounded-full border border-emerald-400/20 bg-emerald-400/10 px-2.5 py-1 text-[11px] font-medium uppercase tracking-wide text-emerald-100">
          live
        </span>
      </div>

      <div className="mt-4 rounded-xl border border-white/5 bg-white/5 p-3">
        <p className="text-[11px] uppercase tracking-[0.24em] text-slate-400">Last seen</p>
        <p className="mt-1 text-sm text-slate-200">{formatRelative(group.lastSeen)}</p>
      </div>

      {group.topic ? (
        <div className="mt-3 text-xs text-slate-400">
          Topic: <span className="text-slate-200">{group.topic}</span>
        </div>
      ) : null}

      {fields.length > 0 ? (
        <div className="mt-4 flex flex-wrap gap-2">
          {fields.map(field => (
            <span
              key={`${group.groupName}-${field.label}`}
              className="rounded-full border border-white/10 bg-white/5 px-3 py-1 text-xs text-slate-200"
            >
              {field.label}: <span className="text-cyan-100">{field.value}</span>
            </span>
          ))}
        </div>
      ) : null}

      <div className="mt-4">
        <p className="text-[11px] uppercase tracking-[0.24em] text-slate-400">Latest data</p>
        <pre className="mt-2 overflow-x-auto rounded-xl bg-slate-950/80 p-3 text-xs leading-5 text-cyan-100">
{JSON.stringify(group.data, null, 2)}
        </pre>
      </div>
    </article>
  )
}

function extractFields(data: unknown) {
  if (!data || typeof data !== 'object' || Array.isArray(data)) {
    return []
  }

  const fields = Object.entries(data as Record<string, unknown>)
    .filter(([, value]) => typeof value === 'number' || typeof value === 'string')
    .map(([label, value]) => ({
      label,
      value: typeof value === 'number' ? String(value) : value,
    }))

  return fields.slice(0, 4) as Array<{ label: string; value: string }>
}

function formatRelative(value: string) {
  const diffMs = Date.now() - new Date(value).getTime()
  const diffSec = Math.max(1, Math.round(diffMs / 1000))

  if (diffSec < 60) {
    return `${diffSec}s ago`
  }

  const diffMin = Math.round(diffSec / 60)
  if (diffMin < 60) {
    return `${diffMin}m ago`
  }

  const diffHour = Math.round(diffMin / 60)
  return `${diffHour}h ago`
}

function Card({
  icon: Icon,
  title,
  value,
  detail,
}: {
  icon: ComponentType<{ className?: string }>
  title: string
  value: string
  detail: string
}) {
  return (
    <div className="rounded-3xl border border-white/10 bg-white/5 p-5 backdrop-blur">
      <Icon className="h-5 w-5 text-cyan-300" />
      <p className="mt-4 text-xs uppercase tracking-[0.24em] text-slate-400">{title}</p>
      <p className="mt-1 text-xl font-semibold text-white">{value}</p>
      <p className="mt-2 text-sm text-slate-300">{detail}</p>
    </div>
  )
}
