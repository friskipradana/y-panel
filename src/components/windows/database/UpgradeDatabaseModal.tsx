import { useEffect, useState } from 'react'
import { CircleArrowUp, ShieldCheck } from 'lucide-react'
import { Button } from '@/components/ui/Button'
import { Field, TextInput } from '@/components/ui/Field'
import { Modal } from '@/components/ui/Modal'
import { Select } from '@/components/ui/Select'
import type { DatabasesWindowState } from './useDatabasesWindow'

const CUSTOM_VERSION_VALUE = '__custom__'

export function UpgradeDatabaseModal({ dbw }: { dbw: DatabasesWindowState }) {
  const { t, engines, upgradeTarget, setUpgradeTarget, upgradeMut } = dbw
  const target = upgradeTarget
  const engine = engines.find((item) => item.id === target?.engine)

  const [version, setVersion] = useState('')
  const [customMode, setCustomMode] = useState(false)

  useEffect(() => {
    if (target) {
      setVersion(target.version || engine?.defaultVersion || '')
      setCustomMode(false)
    }
  }, [target, engine])

  const close = () => {
    if (upgradeMut.isPending) return
    setUpgradeTarget(null)
  }

  const versionsList = engine?.versions ?? []
  const availableVersions = target?.version && !versionsList.includes(target.version)
    ? [target.version, ...versionsList]
    : versionsList

  const options = [
    ...availableVersions.map((v) => ({
      value: v,
      label: v,
      description:
        v === target?.version
          ? t('databases.upgradeCurrentVersion')
          : v === engine?.defaultVersion
            ? t('databases.versionDefault')
            : undefined,
    })),
    { value: CUSTOM_VERSION_VALUE, label: t('databases.versionCustomOption') },
  ]

  const isSameVersion = version === target?.version

  return (
    <Modal
      open={!!target}
      onClose={close}
      title={t('databases.upgradeModalTitle')}
      subtitle={target ? `${target.engineLabel} · ${target.name}` : undefined}
      icon={<CircleArrowUp />}
      size="sm"
      footer={
        <>
          <Button variant="ghost" onClick={close} disabled={upgradeMut.isPending}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="primary"
            loading={upgradeMut.isPending}
            disabled={!target || !version || upgradeMut.isPending}
            onClick={() => {
              if (target && version) {
                upgradeMut.mutate({ id: target.id, version })
              }
            }}
          >
            {isSameVersion ? t('databases.upgradeRecreateAction') : t('databases.upgradeAction')}
          </Button>
        </>
      }
    >
      <div className="space-y-3.5">
        <div className="flex items-center justify-between rounded border border-[var(--win-border)] bg-[var(--panel-surface)] px-3 py-2 text-xs">
          <span className="text-[var(--text-secondary)]">{t('databases.upgradeCurrentLabel')}</span>
          <span className="panel-mono font-medium text-[var(--win-text)]">{target?.version || engine?.defaultVersion || '-'}</span>
        </div>

        <Field label={t('databases.upgradeTargetVersion')} hint={t('databases.upgradeVersionHint')}>
          <Select
            value={customMode ? CUSTOM_VERSION_VALUE : version}
            onChange={(next) => {
              if (next === CUSTOM_VERSION_VALUE) {
                setCustomMode(true)
                setVersion('')
              } else {
                setCustomMode(false)
                setVersion(next)
              }
            }}
            options={options}
          />
        </Field>

        {customMode ? (
          <Field label={t('databases.versionCustomLabel')} hint={t('databases.versionCustomHint')}>
            <TextInput
              mono
              value={version}
              onChange={(event) => setVersion(event.target.value)}
              placeholder={t('databases.versionCustomPlaceholder')}
            />
          </Field>
        ) : null}

        <div className="rounded border border-[var(--win-border)] bg-[var(--panel-surface)] p-3 text-[0.75rem] leading-relaxed text-[var(--text-secondary)]">
          <div className="flex items-center gap-1.5 font-medium text-[var(--win-text)]">
            <ShieldCheck className="h-4 w-4 text-[var(--panel-primary-text)]" strokeWidth={1.75} />
            <span>{t('databases.upgradeDataSafeTitle')}</span>
          </div>
          <p className="mt-1">{t('databases.upgradePreserveNote')}</p>
        </div>
      </div>
    </Modal>
  )
}
