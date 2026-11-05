import { useState, useEffect, useCallback } from 'react';
import type { DemoScenario, DiffResponse, DryRunResult, Dialect } from '../types/schema';

export function useSchemaState() {
  const [demos, setDemos] = useState<DemoScenario[]>([]);
  const [selectedDemoId, setSelectedDemoId] = useState<string>('ecommerce-drift');
  const [inputMode, setInputMode] = useState<'demo' | 'custom'>('demo');

  // Custom inputs
  const [sourceKind, setSourceKind] = useState<'sql' | 'prisma' | 'drizzle' | 'live'>('sql');
  const [sourceValue, setSourceValue] = useState<string>('');
  const [targetKind, setTargetKind] = useState<'sql' | 'prisma' | 'drizzle' | 'live'>('sql');
  const [targetValue, setTargetValue] = useState<string>('');
  const [dialect, setDialect] = useState<Dialect>('postgres');

  // Diff results
  const [diffData, setDiffData] = useState<DiffResponse | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [error, setError] = useState<string | null>(null);

  // Dry run
  const [dryRunConnStr, setDryRunConnStr] = useState<string>('postgres://postgres:postgres@localhost:5432/sandbox');
  const [dryRunResult, setDryRunResult] = useState<DryRunResult | null>(null);
  const [isDryRunning, setIsDryRunning] = useState<boolean>(false);
  const [dryRunError, setDryRunError] = useState<string | null>(null);
  const [isDryRunModalOpen, setIsDryRunModalOpen] = useState<boolean>(false);

  // Active view tab
  const [activeTab, setActiveTab] = useState<'diff' | 'audit' | 'erd' | 'sql'>('diff');

  // Load demos on mount
  useEffect(() => {
    fetch('/api/demos')
      .then((res) => res.json())
      .then((data: DemoScenario[]) => {
        setDemos(data);
        if (data.length > 0) {
          const first = data[0];
          setSelectedDemoId(first.id);
          setSourceValue(first.source_ddl);
          setTargetValue(first.target_ddl);
          runDiffWithParams('demo', first.id, 'demo', first.id, 'postgres');
        }
      })
      .catch((err) => {
        console.warn('Failed loading demos from API:', err);
      });
  }, []);

  const runDiffWithParams = useCallback(
    async (sKind: string, sVal: string, tKind: string, tVal: string, d: Dialect) => {
      setIsLoading(true);
      setError(null);
      try {
        const res = await fetch('/api/diff', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            source_kind: sKind,
            source_value: sVal,
            target_kind: tKind,
            target_value: tVal,
            dialect: d,
          }),
        });
        const data = await res.json();
        if (!res.ok || data.error) {
          throw new Error(data.error || 'Failed to calculate diff');
        }
        setDiffData(data);
      } catch (err: any) {
        setError(err.message || 'An error occurred while calculating schema diff');
      } finally {
        setIsLoading(false);
      }
    },
    []
  );

  const handleSelectDemo = (scenarioId: string) => {
    setSelectedDemoId(scenarioId);
    const demo = demos.find((d) => d.id === scenarioId);
    if (demo) {
      setSourceValue(demo.source_ddl);
      setTargetValue(demo.target_ddl);
      setSourceKind(demo.source_type as any);
      setTargetKind(demo.target_type as any);
      runDiffWithParams('demo', scenarioId, 'demo', scenarioId, dialect);
    }
  };

  const handleRunCustomDiff = () => {
    runDiffWithParams(sourceKind, sourceValue, targetKind, targetValue, dialect);
  };

  const executeDryRun = async () => {
    if (!diffData?.forward_sql) return;
    setIsDryRunning(true);
    setDryRunError(null);
    setDryRunResult(null);

    try {
      const res = await fetch('/api/dry-run', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          connection_string: dryRunConnStr,
          sql_script: diffData.forward_sql,
        }),
      });
      const data = await res.json();
      if (!res.ok || data.error) {
        throw new Error(data.error || 'Dry run failed');
      }
      setDryRunResult(data);
    } catch (err: any) {
      setDryRunError(err.message || 'Dry run connection failed');
    } finally {
      setIsDryRunning(false);
    }
  };

  return {
    demos,
    selectedDemoId,
    inputMode,
    setInputMode,
    sourceKind,
    setSourceKind,
    sourceValue,
    setSourceValue,
    targetKind,
    setTargetKind,
    targetValue,
    setTargetValue,
    dialect,
    setDialect,
    diffData,
    isLoading,
    error,
    activeTab,
    setActiveTab,
    handleSelectDemo,
    handleRunCustomDiff,
    // Dry run
    dryRunConnStr,
    setDryRunConnStr,
    dryRunResult,
    isDryRunning,
    dryRunError,
    isDryRunModalOpen,
    setIsDryRunModalOpen,
    executeDryRun,
  };
}
