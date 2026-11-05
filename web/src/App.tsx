import React from 'react';
import {
  ShieldAlert,
  GitCompare,
  FileCode2,
  Network,
  Play,
  Database,
  AlertTriangle,
} from 'lucide-react';
import { useSchemaState } from './hooks/useSchemaState';
import { ConnectionForm } from './components/ConnectionForm';
import { SafetyAuditAlerts } from './components/SafetyAuditAlerts';
import { SchemaDiffView } from './components/SchemaDiffView';
import { ErdVisualizer } from './components/ErdVisualizer';
import { SqlPreviewDrawer } from './components/SqlPreviewDrawer';
import { DryRunModal } from './components/DryRunModal';

export const App: React.FC = () => {
  const {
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
  } = useSchemaState();

  const diff = diffData?.diff;

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col font-sans selection:bg-indigo-500 selection:text-white">
      {/* Top Navbar */}
      <header className="bg-slate-900 border-b border-slate-800 sticky top-0 z-40">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-14 flex items-center justify-between">
          {/* Logo & Brand */}
          <div className="flex items-center gap-3">
            <div className="w-8 h-8 rounded-lg bg-gradient-to-tr from-indigo-600 to-violet-500 flex items-center justify-center shadow-lg shadow-indigo-500/20">
              <Database className="w-4 h-4 text-white" />
            </div>
            <div className="flex items-center gap-2">
              <span className="font-bold text-base tracking-tight text-white">SchemaGuard</span>
              <span className="text-[10px] bg-indigo-500/10 text-indigo-400 border border-indigo-500/20 px-1.5 py-0.5 rounded font-mono font-semibold">
                v1.0.0
              </span>
            </div>
            <span className="hidden md:inline text-xs text-slate-500 ml-2 border-l border-slate-800 pl-3">
              Zero-Loss Database Drift Auditor & Rollback Generator
            </span>
          </div>

          {/* Right Header Actions */}
          <div className="flex items-center gap-3">
            {diff && (
              <button
                onClick={() => setIsDryRunModalOpen(true)}
                className="bg-emerald-600/90 hover:bg-emerald-600 text-white text-xs font-semibold px-3 py-1.5 rounded-lg flex items-center gap-1.5 transition shadow cursor-pointer"
              >
                <Play className="w-3 h-3 fill-current" />
                Dry-Run Sandbox
              </button>
            )}

            <a
              href="https://github.com/alexandrmotologa/schemaguard"
              target="_blank"
              rel="noopener noreferrer"
              aria-label="GitHub Repository"
              className="text-slate-400 hover:text-slate-200 transition p-1.5 rounded-lg hover:bg-slate-800"
            >
              <svg className="w-4 h-4 fill-current" viewBox="0 0 24 24">
                <path fillRule="evenodd" clipRule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.53 1.032 1.53 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" />
              </svg>
            </a>
          </div>
        </div>
      </header>

      {/* Main Content Area */}
      <main className="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-6 space-y-6">
        {/* Connection Form Bar */}
        <div className="rounded-xl overflow-hidden shadow-lg border border-slate-800">
          <ConnectionForm
            demos={demos}
            selectedDemoId={selectedDemoId}
            onSelectDemo={handleSelectDemo}
            inputMode={inputMode}
            setInputMode={setInputMode}
            sourceKind={sourceKind}
            setSourceKind={setSourceKind}
            sourceValue={sourceValue}
            setSourceValue={setSourceValue}
            targetKind={targetKind}
            setTargetKind={setTargetKind}
            targetValue={targetValue}
            setTargetValue={setTargetValue}
            dialect={dialect}
            setDialect={setDialect}
            onRunDiff={handleRunCustomDiff}
            isLoading={isLoading}
            targetSchema={diffData?.target_schema}
          />
        </div>

        {/* Global Error Notice */}
        {error && (
          <div className="bg-red-950/40 border border-red-500/30 rounded-xl p-4 text-xs text-red-300 flex items-start gap-3">
            <AlertTriangle className="w-5 h-5 text-red-400 shrink-0 mt-0.5" />
            <div>
              <div className="font-semibold text-red-200 text-sm">Schema Inspection Failed</div>
              <div className="mt-1">{error}</div>
            </div>
          </div>
        )}

        {/* View Tabs */}
        {diff && (
          <div className="space-y-4">
            <div className="flex border-b border-slate-800 gap-2 overflow-x-auto pb-1 scrollbar-thin">
              <button
                onClick={() => setActiveTab('diff')}
                className={`flex items-center gap-2 pb-3 px-3 text-xs font-semibold border-b-2 transition cursor-pointer ${
                  activeTab === 'diff'
                    ? 'border-indigo-500 text-indigo-400'
                    : 'border-transparent text-slate-400 hover:text-slate-200'
                }`}
              >
                <GitCompare className="w-4 h-4" />
                Schema Diff
                <span className="bg-slate-800 text-slate-300 px-1.5 py-0.2 rounded-full text-[10px]">
                  {diff.stats.total_changes}
                </span>
              </button>

              <button
                onClick={() => setActiveTab('audit')}
                className={`flex items-center gap-2 pb-3 px-3 text-xs font-semibold border-b-2 transition cursor-pointer ${
                  activeTab === 'audit'
                    ? 'border-indigo-500 text-indigo-400'
                    : 'border-transparent text-slate-400 hover:text-slate-200'
                }`}
              >
                <ShieldAlert className="w-4 h-4" />
                Safety Audit
                {diff.stats.critical_count > 0 && (
                  <span className="bg-red-500/20 text-red-400 border border-red-500/40 px-1.5 py-0.2 rounded-full text-[10px] font-bold">
                    {diff.stats.critical_count} CRITICAL
                  </span>
                )}
              </button>

              <button
                onClick={() => setActiveTab('erd')}
                className={`flex items-center gap-2 pb-3 px-3 text-xs font-semibold border-b-2 transition cursor-pointer ${
                  activeTab === 'erd'
                    ? 'border-indigo-500 text-indigo-400'
                    : 'border-transparent text-slate-400 hover:text-slate-200'
                }`}
              >
                <Network className="w-4 h-4" />
                Visual ERD
              </button>

              <button
                onClick={() => setActiveTab('sql')}
                className={`flex items-center gap-2 pb-3 px-3 text-xs font-semibold border-b-2 transition cursor-pointer ${
                  activeTab === 'sql'
                    ? 'border-indigo-500 text-indigo-400'
                    : 'border-transparent text-slate-400 hover:text-slate-200'
                }`}
              >
                <FileCode2 className="w-4 h-4" />
                SQL Synthesizer & Rollback
              </button>
            </div>

            {/* Active Tab View Body */}
            <div>
              {activeTab === 'diff' && (
                <SchemaDiffView
                  diff={diff}
                  sourceSchema={diffData.source_schema}
                  targetSchema={diffData.target_schema}
                />
              )}

              {activeTab === 'audit' && <SafetyAuditAlerts diff={diff} />}

              {activeTab === 'erd' && (
                <ErdVisualizer
                  diff={diff}
                  sourceSchema={diffData.source_schema}
                  targetSchema={diffData.target_schema}
                />
              )}

              {activeTab === 'sql' && (
                <SqlPreviewDrawer
                  forwardSQL={diffData.forward_sql}
                  rollbackSQL={diffData.rollback_sql}
                  onOpenDryRun={() => setIsDryRunModalOpen(true)}
                />
              )}
            </div>
          </div>
        )}
      </main>

      {/* Dry Run Modal */}
      <DryRunModal
        isOpen={isDryRunModalOpen}
        onClose={() => setIsDryRunModalOpen(false)}
        connStr={dryRunConnStr}
        setConnStr={setDryRunConnStr}
        onExecute={executeDryRun}
        isLoading={isDryRunning}
        result={dryRunResult}
        error={dryRunError}
      />
    </div>
  );
};
export default App;
