import { Folder } from 'lucide-react'
import type { AppShortcut } from '@/types'
import type { DesktopFolder } from '@/store/desktopIconStore'
import { useThemeStore } from '@/store/themeStore'
import { useWallpaperTone } from '@/lib/wallpaperTone'
import { AppIcon } from '@/components/common/AppIcon'

interface Props {
  folder: DesktopFolder
  apps: AppShortcut[]
  editing?: boolean
  dropActive?: boolean
  onOpen: () => void
}

export function DesktopFolderIcon({ folder, apps, editing = false, dropActive = false, onOpen }: Props) {
  const desktopIconStyle = useThemeStore((s) => s.desktopIconStyle)
  const desktopIconSize = useThemeStore((s) => s.desktopIconSize)
  const desktopIconFontSize = useThemeStore((s) => s.desktopIconFontSize)
  const desktopIconFontWeight = useThemeStore((s) => s.desktopIconFontWeight)
  const desktopIconShadow = useThemeStore((s) => s.desktopIconShadow)
  const isDark = useWallpaperTone() === 'dark'

  const containerClass = (() => {
    if (desktopIconStyle === 'solid') {
      return 'bg-[var(--win-content-bg)] border border-[var(--win-border)] shadow-md group-hover:border-[var(--panel-primary-solid)] group-hover:shadow-lg'
    }
    if (desktopIconStyle === 'glass') {
      return isDark
        ? 'bg-slate-900/60 backdrop-blur-md border border-white/20 shadow-md group-hover:bg-slate-900/75 group-hover:border-white/35'
        : 'bg-white/80 backdrop-blur-md border border-white/85 shadow-md group-hover:bg-white/95 group-hover:border-[var(--panel-primary-solid)]'
    }
    if (desktopIconStyle === 'plain') {
      return isDark
        ? 'bg-slate-900/40 backdrop-blur-sm border border-white/15 group-hover:scale-105'
        : 'bg-white/60 backdrop-blur-sm border border-black/10 group-hover:scale-105'
    }
    return isDark
      ? 'bg-black/30 backdrop-blur-md border border-white/15 shadow-md shadow-black/20 group-hover:border-white/30'
      : 'bg-white/55 backdrop-blur-md border border-black/10 shadow-sm group-hover:border-black/25'
  })()

  const labelPillClass =
    desktopIconStyle === 'solid' || desktopIconStyle === 'glass'
      ? isDark
        ? 'rounded-md px-1.5 py-0.5 bg-slate-950/45 text-white/95 backdrop-blur-[2px]'
        : 'rounded-md px-1.5 py-0.5 bg-white/75 text-slate-900 backdrop-blur-[2px]'
      : isDark
        ? 'text-white/95'
        : 'text-slate-800'

  const sizeConfig = {
    small: {
      btnWidth: 'w-[66px]',
      boxSize: 'h-10 w-10 rounded-xl p-1',
      miniIcon: 12,
      emptyIcon: 18,
      maxTextWidth: 'max-w-[62px]',
    },
    medium: {
      btnWidth: 'w-[76px]',
      boxSize: 'h-12 w-12 rounded-2xl p-1.5',
      miniIcon: 14,
      emptyIcon: 22,
      maxTextWidth: 'max-w-[72px]',
    },
    large: {
      btnWidth: 'w-[88px]',
      boxSize: 'h-14 w-14 rounded-2xl p-1.5',
      miniIcon: 17,
      emptyIcon: 26,
      maxTextWidth: 'max-w-[82px]',
    },
  }[desktopIconSize] || {
    btnWidth: 'w-[66px]',
    boxSize: 'h-10 w-10 rounded-xl p-1',
    miniIcon: 12,
    emptyIcon: 18,
    maxTextWidth: 'max-w-[62px]',
  }

  const textSizeClass = {
    small: 'text-[10px]',
    medium: 'text-[11px]',
    large: 'text-[12.5px]',
  }[desktopIconFontSize] || 'text-[11px]'

  const fontWeightClass = {
    normal: 'font-normal',
    medium: 'font-medium',
    bold: 'font-bold',
  }[desktopIconFontWeight] || 'font-medium'

  const shadowClass = desktopIconShadow
    ? isDark
      ? 'drop-shadow-[0_1px_3px_rgba(0,0,0,0.95)] drop-shadow-[0_2px_4px_rgba(0,0,0,0.8)]'
      : 'drop-shadow-[0_1px_2px_rgba(255,255,255,0.9)]'
    : ''

  const preview = apps.slice(0, 4)

  return (
    <button
      type="button"
      onClick={() => {
        if (!editing) onOpen()
      }}
      title={folder.name}
      aria-label={folder.name}
      className={`group flex ${sizeConfig.btnWidth} flex-col items-center gap-1 rounded-xl p-1.5 active:scale-95 ${isDark ? 'hover:bg-white/10' : 'hover:bg-black/5'} focus:outline-none focus-visible:ring-2 focus-visible:ring-[var(--panel-primary-solid)] select-none ${editing ? 'cursor-grab' : 'cursor-pointer'} transition-colors duration-150`}
    >
      <div
        className={`flex ${sizeConfig.boxSize} items-center justify-center transition-all duration-150 ${containerClass} ${
          dropActive ? 'scale-110 ring-2 ring-[var(--panel-primary-solid)]' : ''
        }`}
      >
        {preview.length > 0 ? (
          <div className="grid h-full w-full grid-cols-2 grid-rows-2 place-items-center gap-0.5">
            {preview.map((app) => (
              <AppIcon
                key={app.id}
                kind={app.windowId || app.id}
                iconKey={app.iconKey}
                iconColor={app.iconColor}
                size={sizeConfig.miniIcon}
              />
            ))}
          </div>
        ) : (
          <Folder size={sizeConfig.emptyIcon} strokeWidth={1.75} className="text-[var(--panel-primary-text)] opacity-85" />
        )}
      </div>
      <span
        className={`${sizeConfig.maxTextWidth} line-clamp-2 leading-tight text-center ${textSizeClass} ${fontWeightClass} ${shadowClass} ${labelPillClass}`}
      >
        {folder.name}
      </span>
    </button>
  )
}
