import { useState } from 'react'
import type { FormEvent } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Loader2 } from 'lucide-react'
import { useI18n } from '../../i18n'
import { evolutionApi } from '../../shared/services/evolution'
import { Card } from '../../shared/ui/Card'
import { CardSkeleton } from '../../shared/ui/Skeleton'

interface EvolutionTask {
  id: number
  status: string
  current_generation?: number
  max_generations: number
  best_score?: number
}

interface Genome {
  id: number
  role: string
  score: number
  max_drawdown: number
  created_at?: string
}

type Tab = 'optimize' | 'library'

export function EvolutionPage() {
  const { t } = useI18n()
  const [tab, setTab] = useState<Tab>('optimize')

  return (
    <div>
      {/* Tab switcher */}
      <div className="flex gap-2 mb-6">
        <TabButton
          active={tab === 'optimize'}
          onClick={() => setTab('optimize')}
          label={t('evolution.optimize')}
        />
        <TabButton
          active={tab === 'library'}
          onClick={() => setTab('library')}
          label={t('evolution.library')}
        />
      </div>

      {tab === 'optimize' ? <OptimizeTab /> : <LibraryTab />}
    </div>
  )
}

function TabButton({
  active,
  onClick,
  label,
}: {
  active: boolean
  onClick: () => void
  label: string
}) {
  return (
    <button
      onClick={onClick}
      className={`px-4 py-2 rounded-lg text-sm font-medium transition-colors ${
        active
          ? 'bg-qs-accent/10 text-qs-accent border border-qs-accent/30'
          : 'text-slate-400 hover:text-slate-200 border border-transparent'
      }`}
    >
      {label}
    </button>
  )
}

function OptimizeTab() {
  const { t } = useI18n()
  const queryClient = useQueryClient()

  const [populationSize, setPopulationSize] = useState('300')
  const [maxGenerations, setMaxGenerations] = useState('25')
  const [spawnMode, setSpawnMode] = useState('inherit')

  const { data: tasks, isLoading } = useQuery<EvolutionTask[]>({
    queryKey: ['evolution-tasks'],
    queryFn: evolutionApi.listTasks,
    refetchInterval: 5000,
  })

  const runningTask = tasks?.find(
    (task) => task.status === 'running' || task.status === 'RUNNING',
  )

  const createMut = useMutation({
    mutationFn: () =>
      evolutionApi.createTask({
        population_size: Number(populationSize),
        max_generations: Number(maxGenerations),
        spawn_mode: spawnMode,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['evolution-tasks'] })
    },
  })

  function handleSubmit(e: FormEvent) {
    e.preventDefault()
    createMut.mutate()
  }

  if (isLoading) {
    return (
      <div className="space-y-4">
        <CardSkeleton />
        <CardSkeleton />
      </div>
    )
  }

  if (runningTask) {
    const progress = runningTask.current_generation !== undefined
      ? `${runningTask.current_generation} / ${runningTask.max_generations}`
      : '—'

    return (
      <Card>
        <h3 className="text-sm font-medium text-qs-accent mb-4">
          {t('evolution.running')}
        </h3>
        <div className="grid grid-cols-2 gap-4">
          <div>
            <p className="text-xs text-slate-500">{t('evolution.current_gen')}</p>
            <p className="text-lg font-mono text-slate-200">{progress}</p>
          </div>
          <div>
            <p className="text-xs text-slate-500">{t('evolution.best_score')}</p>
            <p className="text-lg font-mono text-slate-200">
              {runningTask.best_score?.toFixed(4) ?? '—'}
            </p>
          </div>
        </div>
        {/* Progress bar */}
        {runningTask.current_generation !== undefined && (
          <div className="mt-4 h-2 bg-slate-800 rounded-full overflow-hidden">
            <div
              className="h-full bg-qs-accent rounded-full transition-all"
              style={{
                width: `${(runningTask.current_generation / runningTask.max_generations) * 100}%`,
              }}
            />
          </div>
        )}
      </Card>
    )
  }

  return (
    <Card>
      <h3 className="text-sm font-medium text-slate-400 mb-4">
        {t('evolution.no_task')}
      </h3>
      <form onSubmit={handleSubmit} className="space-y-4">
        <div>
          <label className="block text-sm text-slate-400 mb-1.5">
            {t('evolution.population_size')}
          </label>
          <input
            type="number"
            value={populationSize}
            onChange={(e) => setPopulationSize(e.target.value)}
            min={10}
            className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm font-mono focus:outline-none focus:border-qs-accent transition-colors"
          />
        </div>

        <div>
          <label className="block text-sm text-slate-400 mb-1.5">
            {t('evolution.generations')}
          </label>
          <input
            type="number"
            value={maxGenerations}
            onChange={(e) => setMaxGenerations(e.target.value)}
            min={1}
            className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm font-mono focus:outline-none focus:border-qs-accent transition-colors"
          />
        </div>

        <div>
          <label className="block text-sm text-slate-400 mb-1.5">
            {t('evolution.spawn_mode')}
          </label>
          <select
            value={spawnMode}
            onChange={(e) => setSpawnMode(e.target.value)}
            className="w-full px-3 py-2.5 rounded-lg bg-slate-900/80 border border-slate-700 text-slate-200 text-sm focus:outline-none focus:border-qs-accent transition-colors"
          >
            <option value="inherit">{t('evolution.inherit')}</option>
            <option value="random_once">{t('evolution.random_once')}</option>
          </select>
        </div>

        <button
          type="submit"
          disabled={createMut.isPending}
          className="w-full py-2.5 rounded-lg bg-qs-accent text-slate-900 font-semibold text-sm hover:brightness-110 transition-all disabled:opacity-50 flex items-center justify-center gap-2"
        >
          {createMut.isPending && <Loader2 className="w-4 h-4 animate-spin" />}
          {t('evolution.start_optimization')}
        </button>
      </form>
    </Card>
  )
}

function LibraryTab() {
  const { t } = useI18n()
  const queryClient = useQueryClient()

  const { data: champion, isLoading: champLoading } = useQuery<Genome>({
    queryKey: ['genome-champion'],
    queryFn: evolutionApi.champion,
  })

  const { data: challengers, isLoading: challLoading } = useQuery<Genome[]>({
    queryKey: ['genome-challengers'],
    queryFn: evolutionApi.challengers,
  })

  const promoteMut = useMutation({
    mutationFn: (id: number) => evolutionApi.promote(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['genome-champion'] })
      queryClient.invalidateQueries({ queryKey: ['genome-challengers'] })
    },
  })

  function handlePromote(id: number) {
    if (window.confirm(t('evolution.promote_confirm'))) {
      promoteMut.mutate(id)
    }
  }

  if (champLoading || challLoading) {
    return (
      <div className="space-y-3">
        <CardSkeleton />
        <CardSkeleton />
        <CardSkeleton />
      </div>
    )
  }

  return (
    <div className="space-y-3">
      {champion && (
        <GenomeCard
          genome={champion}
          role="champion"
          t={t}
        />
      )}

      {challengers?.map((g) => (
        <GenomeCard
          key={g.id}
          genome={g}
          role={g.role === 'retired' ? 'retired' : 'challenger'}
          t={t}
          onPromote={() => handlePromote(g.id)}
          promoting={promoteMut.isPending}
        />
      ))}

      {!champion && (!challengers || challengers.length === 0) && (
        <Card className="text-center py-8">
          <p className="text-sm text-slate-500">{t('common.empty')}</p>
        </Card>
      )}
    </div>
  )
}

function GenomeCard({
  genome,
  role,
  t,
  onPromote,
  promoting,
}: {
  genome: Genome
  role: 'champion' | 'challenger' | 'retired'
  t: (key: string) => string
  onPromote?: () => void
  promoting?: boolean
}) {
  const badgeStyles = {
    champion: 'bg-qs-accent/10 text-qs-accent',
    challenger: 'bg-yellow-500/10 text-yellow-400',
    retired: 'bg-slate-500/10 text-slate-500',
  }

  const roleLabel = {
    champion: t('evolution.champion'),
    challenger: t('evolution.challenger'),
    retired: t('evolution.retired'),
  }

  return (
    <Card className="flex items-center gap-4">
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-2 mb-2">
          <span
            className={`px-2.5 py-0.5 rounded-full text-xs font-medium ${badgeStyles[role]}`}
          >
            {roleLabel[role]}
          </span>
        </div>
        <div className="flex gap-6 text-sm">
          <div>
            <span className="text-slate-500">{t('evolution.score')}: </span>
            <span className="font-mono text-slate-200">
              {genome.score.toFixed(4)}
            </span>
          </div>
          <div>
            <span className="text-slate-500">{t('evolution.max_drawdown')}: </span>
            <span className="font-mono text-slate-200">
              {(genome.max_drawdown * 100).toFixed(2)}%
            </span>
          </div>
          {genome.created_at && (
            <span className="text-xs text-slate-600">
              {new Date(genome.created_at).toLocaleDateString()}
            </span>
          )}
        </div>
      </div>

      {role === 'challenger' && onPromote && (
        <button
          onClick={onPromote}
          disabled={promoting}
          className="px-3 py-1.5 rounded-lg bg-qs-accent text-slate-900 text-xs font-semibold hover:brightness-110 transition-all disabled:opacity-50"
        >
          {t('evolution.promote')}
        </button>
      )}
    </Card>
  )
}
