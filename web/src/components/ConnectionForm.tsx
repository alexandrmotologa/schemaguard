import React from 'react';
import { Database, Play, FileCode, Server, Sparkles } from 'lucide-react';
import type { DemoScenario, Dialect } from '../types/schema';

interface ConnectionFormProps {
  demos: DemoScenario[];
  selectedDemoId: string;
  onSelectDemo: (id: string) => void;
  inputMode: 'demo' | 'custom';
  setInputMode: (mode: 'demo' | 'custom') => void;
  sourceKind: 'sql' | 'prisma' | 'live';
  setSourceKind: (k: 'sql' | 'prisma' | 'live') => void;
  sourceValue: string;
  setSourceValue: (v: string) => void;
  targetKind: 'sql' | 'prisma' | 'live';
  setTargetKind: (k: 'sql' | 'prisma' | 'live') => void;
  targetValue: string;
  setTargetValue: (v: string) => void;
  dialect: Dialect;
  setDialect: (d: Dialect) => void;
  onRunDiff: () => void;
  isLoading: boolean;
}

export const ConnectionForm: React.FC<ConnectionFormProps> = ({
  demos,
  selectedDemoId,
  onSelectDemo,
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
  onRunDiff,
  isLoading,
}) => {
  return (
    <div className="bg-slate-900 border-b border-slate-800 p-4">
      <div className="flex flex-wrap items-center justify-between gap-4">
        {/* Left: Mode Toggle & Demo Picker */}
        <div className="flex items-center gap-3">
          <div className="flex bg-slate-950 p-1 rounded-lg border border-slate-800 text-xs">
            <button
              onClick={() => setInputMode('demo')}
              className={`px-3 py-1.5 rounded-md font-medium transition flex items-center gap-1.5 ${
                inputMode === 'demo'
                  ? 'bg-indigo-600 text-white shadow'
                  : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              <Sparkles className="w-3.5 h-3.5" />
              Demo Scenarios
            </button>
            <button
              onClick={() => setInputMode('custom')}
              className={`px-3 py-1.5 rounded-md font-medium transition flex items-center gap-1.5 ${
                inputMode === 'custom'
                  ? 'bg-indigo-600 text-white shadow'
                  : 'text-slate-400 hover:text-slate-200'
              }`}
            >
              <FileCode className="w-3.5 h-3.5" />
              Custom / Live DB
            </button>
          </div>

          {inputMode === 'demo' ? (
            <div className="flex items-center gap-2">
              <span className="text-xs text-slate-400">Scenario:</span>
              <select
                value={selectedDemoId}
                onChange={(e) => onSelectDemo(e.target.value)}
                className="bg-slate-950 border border-slate-700 rounded-md px-3 py-1.5 text-xs text-slate-200 font-medium focus:outline-none focus:border-indigo-500"
              >
                {demos.map((d) => (
                  <option key={d.id} value={d.id}>
                    {d.title}
                  </option>
                ))}
              </select>
            </div>
          ) : (
            <div className="flex items-center gap-2">
              <span className="text-xs text-slate-400">Dialect:</span>
              <select
                value={dialect}
                onChange={(e) => setDialect(e.target.value as Dialect)}
                className="bg-slate-950 border border-slate-700 rounded-md px-3 py-1.5 text-xs text-slate-200 focus:outline-none focus:border-indigo-500"
              >
                <option value="postgres">PostgreSQL</option>
                <option value="mysql">MySQL 8.0</option>
              </select>
            </div>
          )}
        </div>

        {/* Right: Run Diff Button */}
        <button
          onClick={onRunDiff}
          disabled={isLoading}
          className="bg-gradient-to-r from-indigo-500 to-indigo-600 hover:from-indigo-600 hover:to-indigo-700 disabled:opacity-50 text-white text-xs font-semibold px-4 py-2 rounded-lg flex items-center gap-2 shadow-lg shadow-indigo-500/20 transition cursor-pointer"
        >
          <Play className="w-3.5 h-3.5 fill-current" />
          {isLoading ? 'Auditing Schema...' : 'Run Drift Audit'}
        </button>
      </div>

      {/* Expanded Custom Input Editors when in custom mode */}
      {inputMode === 'custom' && (
        <div className="mt-4 grid grid-cols-1 lg:grid-cols-2 gap-4 pt-4 border-t border-slate-800">
          {/* Source Input */}
          <div className="bg-slate-950 border border-slate-800 rounded-lg p-3">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-center gap-2">
                <Database className="w-3.5 h-3.5 text-slate-400" />
                <span className="text-xs font-medium text-slate-200">Source (Current / Production)</span>
              </div>
              <div className="flex gap-1">
                {(['sql', 'prisma', 'live'] as const).map((k) => (
                  <button
                    key={k}
                    onClick={() => setSourceKind(k)}
                    className={`px-2 py-0.5 rounded text-[10px] font-semibold uppercase ${
                      sourceKind === k
                        ? 'bg-slate-800 text-indigo-400 border border-indigo-500/40'
                        : 'text-slate-500 hover:text-slate-300'
                    }`}
                  >
                    {k}
                  </button>
                ))}
              </div>
            </div>
            {sourceKind === 'live' ? (
              <input
                type="text"
                placeholder="postgres://user:password@localhost:5432/dbname"
                value={sourceValue}
                onChange={(e) => setSourceValue(e.target.value)}
                className="w-full bg-slate-900 border border-slate-700 rounded px-3 py-1.5 text-xs text-slate-200 font-mono focus:outline-none focus:border-indigo-500"
              />
            ) : (
              <textarea
                placeholder={sourceKind === 'prisma' ? 'model User { id Int @id ... }' : 'CREATE TABLE users ( ... );'}
                value={sourceValue}
                onChange={(e) => setSourceValue(e.target.value)}
                rows={4}
                className="w-full bg-slate-900 border border-slate-700 rounded p-2 text-xs text-slate-200 font-mono resize-none focus:outline-none focus:border-indigo-500"
              />
            )}
          </div>

          {/* Target Input */}
          <div className="bg-slate-950 border border-slate-800 rounded-lg p-3">
            <div className="flex items-center justify-between mb-2">
              <div className="flex items-center gap-2">
                <Server className="w-3.5 h-3.5 text-indigo-400" />
                <span className="text-xs font-medium text-slate-200">Target (Desired / Staging)</span>
              </div>
              <div className="flex gap-1">
                {(['sql', 'prisma', 'live'] as const).map((k) => (
                  <button
                    key={k}
                    onClick={() => setTargetKind(k)}
                    className={`px-2 py-0.5 rounded text-[10px] font-semibold uppercase ${
                      targetKind === k
                        ? 'bg-slate-800 text-indigo-400 border border-indigo-500/40'
                        : 'text-slate-500 hover:text-slate-300'
                    }`}
                  >
                    {k}
                  </button>
                ))}
              </div>
            </div>
            {targetKind === 'live' ? (
              <input
                type="text"
                placeholder="postgres://user:password@staging-host:5432/dbname"
                value={targetValue}
                onChange={(e) => setTargetValue(e.target.value)}
                className="w-full bg-slate-900 border border-slate-700 rounded px-3 py-1.5 text-xs text-slate-200 font-mono focus:outline-none focus:border-indigo-500"
              />
            ) : (
              <textarea
                placeholder={targetKind === 'prisma' ? 'model User { id Int @id ... }' : 'CREATE TABLE users ( ... );'}
                value={targetValue}
                onChange={(e) => setTargetValue(e.target.value)}
                rows={4}
                className="w-full bg-slate-900 border border-slate-700 rounded p-2 text-xs text-slate-200 font-mono resize-none focus:outline-none focus:border-indigo-500"
              />
            )}
          </div>
        </div>
      )}
    </div>
  );
};
