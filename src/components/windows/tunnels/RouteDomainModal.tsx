import { useMemo, useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ExternalLink, Globe2 } from 'lucide-react'
import { toast } from 'sonner'
import { createTunnel, getCFConfig, getCFZones, listCloudflareTunnelProfiles, listTunnels, updateTunnel } from '@/api/agent'
import { alertLib } from '@/lib/alert'
import { Badge } from '@/components/ui/Badge'
import { Button } from '@/components/ui/Button'
import { Field, TextInput } from '@/components/ui/Field'
import { IconButton } from '@/components/ui/IconButton'
import { Modal } from '@/components/ui/Modal'
import { Select } from '@/components/ui/Select'
import { SUBDOMAIN_RE, slugifyRoutePart } from './tunnelForms'
import { useI18n } from '@/lib/i18n'
import { useWindowStore } from '@/store/windowStore'
import { openCloudflareSettings, useCanOpenCloudflareSettings } from './openCloudflareSettings'

// Something a tunnel can be pointed at: where it listens on this machine
export interface RouteTarget {
  key: string
  host: string
  port: number
  label: string
}

// What a window hands over to open the dialog
export interface RouteSubject {
  /** Stable id, so the form starts afresh for another subject */
  id: string
  /** Its name; the route and the subdomain start from it */
  name: string
  kind: 'container' | 'project' | 'waha' | 'k8s-service' | 'studio-page'
  targets: RouteTarget[]
  /** A project's id, kept on the route made for it */
  projectId?: number
  /** Already-linked custom hostname for a studio page */
  linkedHost?: string
}

interface RouteDomainModalProps {
  subject: RouteSubject | null
  onClose: () => void
  /** Called with the address once its route is made (the WAHA dashboard saves it as its address) */
  onConnected?: (hostname: string) => void
}

// Points a domain of the account's Cloudflare at something this machine serves: a route of a tunnel profile.
// Routes that already lead there come first; another one is added only on request.
export function RouteDomainModal({ subject, onClose, onConnected }: RouteDomainModalProps) {
  // a fresh form for every subject
  return <DomainForm key={subject?.id ?? 'none'} subject={subject} onClose={onClose} onConnected={onConnected} />
}

function DomainForm({ subject, onClose, onConnected }: RouteDomainModalProps) {
  const { t } = useI18n()
  const canOpenSettings = useCanOpenCloudflareSettings()
  const qc = useQueryClient()
  const open = !!subject
  const name = subject?.name ?? ''
  const kind = subject?.kind ?? 'container'
  const targets = useMemo(() => subject?.targets ?? [], [subject])

  const config = useQuery({ queryKey: ['cf-config'], queryFn: getCFConfig, enabled: open, staleTime: 30_000 })
  const ready = config.data?.configured === true && config.data.status === 'active'
  const zones = useQuery({ queryKey: ['cf-zones'], queryFn: getCFZones, enabled: open && ready, staleTime: 30_000 })
  const profiles = useQuery({ queryKey: ['cloudflare-tunnel-profiles'], queryFn: listCloudflareTunnelProfiles, enabled: open && ready, staleTime: 15_000 })
  const routes = useQuery({ queryKey: ['tunnels', 'for-route-dialog'], queryFn: () => listTunnels({ limit: 100, offset: 0 }), enabled: open && ready, staleTime: 15_000 })

  const [targetKey, setTargetKey] = useState(targets[0]?.key ?? '')
  const [protocol, setProtocol] = useState('http')
  const [profileId, setProfileId] = useState('')
  const [zoneId, setZoneId] = useState('')
  const [subdomain, setSubdomain] = useState(slugifyRoutePart(name))
  // a container that already has a tunnel shows it first; a new one is added only on request
  const [adding, setAdding] = useState(false)

  const target = targets.find((item) => item.key === targetKey)
  const zoneList = Array.isArray(zones.data) ? zones.data : []
  const profileList = profiles.data ?? []
  const effectiveProfile = profileId || (profileList.length === 1 ? profileList[0].id : '')
  const effectiveZone = zoneId || (zoneList.length === 1 ? zoneList[0].id : '')
  const zone = zoneList.find((z) => z.id === effectiveZone)
  const labelValid = SUBDOMAIN_RE.test(subdomain)
  const hostname = zone && labelValid ? (subdomain === '@' ? zone.name : `${subdomain}.${zone.name}`) : ''

  // routes that already lead to this container
  const linked = (routes.data?.items ?? []).filter((route) => {
    // the target of the dashboard of WAHA is the panel itself, which other routes lead to as well: nothing is "linked" to it
    if (kind === 'waha') return false
    if (kind === 'studio-page') {
      const want = (subject?.linkedHost ?? '').trim().toLowerCase()
      return Boolean(want) && (route.cfHostname || '').trim().toLowerCase() === want
    }
    if (subject?.projectId && route.projectId === subject.projectId) return true
    try {
      const url = new URL(route.targetUrl)
      return targets.some((item) => String(item.port) === (url.port || (url.protocol === 'https:' ? '443' : '80')) && [item.host, 'localhost', '127.0.0.1'].includes(url.hostname))
    } catch {
      return false
    }
  })

  // the dashboard of WAHA takes over the route its address already has: a second one would leave the old one in place
  const existing = kind === 'waha' && hostname ? (routes.data?.items ?? []).find((route) => (route.cfHostname || '').toLowerCase() === hostname) : undefined
  const targetUrl = `${protocol}://${target?.host}:${target?.port}`

  const create = useMutation({
    mutationFn: async () => {
      const payload = {
        name: name || subdomain,
        subdomain,
        domain: zone?.name ?? '',
        zoneId: effectiveZone,
        path: '',
        protocol,
        ip: target?.host ?? 'localhost',
        port: String(target?.port ?? ''),
        projectId: subject?.projectId ?? null,
      }
      return existing ? updateTunnel(existing.id, payload) : createTunnel({ ...payload, profileId: effectiveProfile })
    },
    onSuccess: (res) => {
      toast.success(t('docker.domain.created', { host: hostname }), { description: res.message })
      void qc.invalidateQueries({ queryKey: ['tunnels'] })
      void qc.invalidateQueries({ queryKey: ['cloudflare-tunnel-profiles'] })
      void qc.invalidateQueries({ queryKey: ['cloudflare-profile-routes'] })
      onConnected?.(hostname)
      onClose()
    },
    onError: (e) =>
      alertLib.fire(t('docker.domain.failed'), (e as { response?: { data?: { error?: string } } })?.response?.data?.error ?? t('docker.unknownError'), 'error', 'apps'),
  })

  const submit = async () => {
    if (existing && existing.targetUrl !== targetUrl) {
      const ok = await alertLib.confirm(
        t('notify.waha.replaceRouteTitle'),
        t('notify.waha.replaceRouteText', { host: hostname, from: existing.targetUrl, to: targetUrl }),
        t('notify.waha.replaceRouteAction'),
      )
      if (!ok) return
    }
    create.mutate()
  }

  const openCloudflare = () => {
    useWindowStore.getState().openWindow('tunnels')
    onClose()
  }

  const canSubmit = ready && !!target && !!effectiveProfile && !!zone && labelValid
  const waiting = routes.isLoading
  // the form is the first thing only when nothing is linked yet
  const showForm = ready && targets.length > 0 && !waiting && (adding || linked.length === 0)

  const linkedList = linked.length > 0 ? (
    <div className="space-y-1.5">
      <p className="panel-section-label">{t('docker.domain.linkedCount', { count: linked.length })}</p>
      <ul className="divide-y divide-[var(--win-border)] rounded-xl border border-[var(--win-border)]">
        {linked.map((route) => (
          <li key={route.id} className="flex items-center gap-2 px-3 py-2 text-[12.5px]">
            <span className="min-w-0 flex-1">
              <span className="panel-mono block truncate">{route.cfHostname || route.name}</span>
              <span className="panel-mono block truncate text-[11px] text-[var(--text-secondary)]">{route.targetUrl}</span>
            </span>
            <Badge tone={route.status === 'active' ? 'success' : route.status === 'error' ? 'danger' : 'warning'} dot>
              {t(`tunnels.status.${route.status}`)}
            </Badge>
            {route.cfHostname ? (
              <IconButton label={t('docker.domain.open')} onClick={() => window.open(`https://${route.cfHostname}`, '_blank', 'noopener,noreferrer')}>
                <ExternalLink className="h-3.5 w-3.5" />
              </IconButton>
            ) : null}
          </li>
        ))}
      </ul>
    </div>
  ) : null

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('docker.domain.title')}
      subtitle={name}
      icon={<Globe2 />}
      size="md"
      footer={
        !ready ? (
          <>
            <Button variant="ghost" onClick={onClose}>{t('common.cancel')}</Button>
            <Button variant="primary" onClick={openCloudflare}>{t('docker.domain.openCloudflare')}</Button>
          </>
        ) : showForm ? (
          <>
            <Button variant="ghost" onClick={() => (linked.length > 0 ? setAdding(false) : onClose())}>{t('common.cancel')}</Button>
            <Button variant="primary" loading={create.isPending} disabled={!canSubmit} onClick={() => void submit()}>
              {t('docker.domain.connect')}
            </Button>
          </>
        ) : (
          <Button variant="ghost" onClick={onClose}>{t('common.close')}</Button>
        )
      }
    >
      {config.isLoading || (ready && waiting) ? (
        <p className="text-[12.5px] text-[var(--text-secondary)]">{t('docker.loadingList')}</p>
      ) : !ready ? (
        <div className="panel-alert flex-wrap">
          <span className="min-w-0 flex-1 basis-56">{canOpenSettings ? t('docker.domain.notConfigured') : t('tunnels.notConfiguredDemo')}</span>
          {canOpenSettings ? (
            <Button size="sm" variant="outline" onClick={() => { onClose(); openCloudflareSettings() }}>
              {t('tunnels.openCloudflareSettings')}
            </Button>
          ) : null}
        </div>
      ) : targets.length === 0 ? (
        <p className="panel-alert">{t(kind === 'project' ? 'projects.domain.noPort' : 'docker.domain.noPort')}</p>
      ) : (
        <div className="space-y-3.5">
          {linkedList}

          {!showForm ? (
            <Button variant="outline" onClick={() => setAdding(true)}>
              {t('docker.domain.addAnother')}
            </Button>
          ) : (
            <div className="space-y-3.5">
              <p className="text-[12.5px] text-[var(--text-secondary)]">{t(linked.length > 0 ? 'docker.domain.addHint' : kind === 'project' ? 'projects.domain.hint' : kind === 'waha' ? 'notify.waha.routeHint' : kind === 'studio-page' ? 'studio.domain.hint' : 'docker.domain.hint')}</p>

              <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_8.5rem]">
                <Field label={t('docker.domain.profile')} hint={profileList.length === 0 && !profiles.isLoading ? t('docker.domain.noProfile') : undefined}>
                  <Select
                    value={effectiveProfile}
                    onChange={setProfileId}
                    options={profileList.map((p) => ({ value: p.id, label: p.name || p.id }))}
                    placeholder={t('docker.domain.pickProfile')}
                    searchable
                    searchPlaceholder={t('docker.domain.searchProfile')}
                  />
                </Field>
                <Field label={t('docker.domain.protocol')}>
                  <Select value={protocol} onChange={setProtocol} options={[{ value: 'http', label: 'http' }, { value: 'https', label: 'https' }]} />
                </Field>
              </div>

              <Field label={t('docker.domain.target')} hint={t(kind === 'waha' ? 'notify.waha.routeTargetHint' : 'docker.domain.targetHint')}>
                <Select value={targetKey} onChange={setTargetKey} options={targets.map((item) => ({ value: item.key, label: item.label }))} />
              </Field>

              <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
                <Field label={t('docker.domain.subdomain')} error={subdomain !== '' && !labelValid ? t('docker.domain.subdomainInvalid') : undefined}>
                  <TextInput mono value={subdomain} maxLength={63} autoComplete="off" invalid={subdomain !== '' && !labelValid} onChange={(e) => setSubdomain(e.target.value.toLowerCase().trim())} />
                </Field>
                <Field label={t('docker.domain.domain')}>
                  <Select
                    value={effectiveZone}
                    onChange={setZoneId}
                    options={zoneList.map((z) => ({ value: z.id, label: z.name }))}
                    placeholder={t('docker.domain.pickDomain')}
                    searchable
                    searchPlaceholder={t('docker.domain.searchDomain')}
                  />
                </Field>
              </div>

              {hostname ? (
                <p className="panel-mono rounded-lg border border-[var(--win-border)] bg-[var(--panel-surface)] px-3 py-2 text-[12.5px]">
                  https://{hostname} &rarr; {protocol}://{target?.host}:{target?.port}
                </p>
              ) : null}
            </div>
          )}
        </div>
      )}
    </Modal>
  )
}
