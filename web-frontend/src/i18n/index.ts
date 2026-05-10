import { createContext, useContext, useState, createElement } from 'react'
import type { ReactNode } from 'react'
import zh from './zh.json'
import en from './en.json'

type Locale = 'zh' | 'en'
const translations: Record<Locale, Record<string, any>> = { zh, en }

interface I18nContextType {
  locale: Locale
  setLocale: (l: Locale) => void
  t: (key: string) => string
}

const I18nContext = createContext<I18nContextType>(null!)

export function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocale] = useState<Locale>('zh')

  const t = (key: string): string => {
    const keys = key.split('.')
    let val: any = translations[locale]
    for (const k of keys) {
      val = val?.[k]
    }
    return typeof val === 'string' ? val : key
  }

  return createElement(I18nContext.Provider, { value: { locale, setLocale, t } }, children)
}

export function useI18n() {
  return useContext(I18nContext)
}
