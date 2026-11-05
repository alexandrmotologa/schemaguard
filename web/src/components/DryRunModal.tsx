import React from 'react';
import { X, Play, CheckCircle2, XCircle, Terminal, ShieldCheck } from 'lucide-react';
import type { DryRunResult } from '../types/schema';

interface DryRunModalProps {
  isOpen: boolean;
  onClose: () => void;
  connStr: string;
  setConnStr: (v: string) => void;
  onExecute: () => void;
  isLoading: boolean;
  result: DryRunResult | null;
  error: string | null;
}

export const DryRunModal: React.FC<DryRunModalProps> = ({
  isOpen,
  onClose,
  connStr,
  setConnStr,
  onExecute,
  isLoading,
  result,
  error,
}) => {
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 bg-black/80 backdrop-blur-sm flex items-center justify-center p-4">
      <div className="bg-slate-900 border border-slate-800 rounded-2xl w-full max-w-2xl max-h-[85vh] flex flex-col shadow-2xl overflow-hidden animate-in fade-in zoom-in-95 duration-150">
        {/* Modal Header */}
        <div className="bg-slate-950 px-5 py-4 border-b border-slate-800 flex items-center justify-between">
          <div className="flex items-center gap-2.5">
            <ShieldCheck className="w-5 h-5 text-emerald-400" />
            <div>
              <h2 className="text-sm font-bold text-slate-100">Transactional Dry-Run Sandbox</h2>
              <p className="text-[11px] text-slate-400">
                Executes DDL statements inside an isolated transaction and performs an immediate ROLLBACK.
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="text-slate-400 hover:text-slate-200 p-1 rounded-lg hover:bg-slate-800 transition cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="p-5 space-y-4 overflow-y-auto flex-1">
          {/* Connection String Input */}
          <div className="space-y-1.5">
            <label className="text-xs font-semibold text-slate-300">
              Target Database Connection URL (PostgreSQL)
            </label>
            <div className="flex flex-col sm:flex-row gap-2">
              <input
                type="text"
                value={connStr}
                onChange={(e) => setConnStr(e.target.value)}
                placeholder="postgres://user:password@localhost:5432/staging_db"
                className="flex-1 bg-slate-950 border border-slate-700 rounded-lg px-3 py-2 text-xs text-slate-200 font-mono focus:outline-none focus:border-indigo-500"
              />
              <button
                onClick={onExecute}
                disabled={isLoading}
                className="bg-emerald-600 hover:bg-emerald-700 disabled:opacity-50 text-white text-xs font-bold px-4 py-2 rounded-lg flex items-center justify-center gap-1.5 transition cursor-pointer shrink-0 shadow-lg shadow-emerald-600/20"
              >
                <Play className="w-3.5 h-3.5 fill-current" />
                {isLoading ? 'Simulating...' : 'Run Simulation'}
              </button>
            </div>
          </div>

          {/* Error Alert */}
          {error && (
            <div className="bg-red-950/40 border border-red-500/30 rounded-xl p-3 text-xs text-red-300 flex items-start gap-2">
              <XCircle className="w-4 h-4 text-red-400 shrink-0 mt-0.5" />
              <div>
                <div className="font-semibold text-red-200">Simulation Error</div>
                <div>{error}</div>
              </div>
            </div>
          )}

          {/* Terminal Logs Output */}
          <div className="bg-slate-950 border border-slate-800 rounded-xl p-4 font-mono text-xs text-slate-300 space-y-2">
            <div className="flex items-center justify-between text-slate-500 border-b border-slate-800 pb-2 mb-2">
              <div className="flex items-center gap-1.5">
                <Terminal className="w-3.5 h-3.5" />
                <span>Simulation Console</span>
              </div>
              {result && (
                <span className="text-[10px] text-slate-400">
                  {result.statements_executed} executed in {result.total_duration_ms.toFixed(2)}ms
                </span>
              )}
            </div>

            {!result && !isLoading && !error && (
              <div className="text-slate-600 italic py-6 text-center">
                Click "Run Simulation" to execute the migration statements inside a transactional rollback sandbox.
              </div>
            )}

            {isLoading && (
              <div className="text-indigo-400 animate-pulse py-6 text-center">
                Connecting to database and running statements inside isolated BEGIN ... ROLLBACK transaction...
              </div>
            )}

            {result && (
              <div className="space-y-1.5 max-h-64 overflow-y-auto">
                {result.statements.map((stmt) => (
                  <div
                    key={stmt.index}
                    className={`flex items-start justify-between p-2 rounded ${
                      stmt.status === 'SUCCESS' ? 'bg-slate-900/60' : 'bg-red-950/30 text-red-300'
                    }`}
                  >
                    <div className="flex items-start gap-2 truncate pr-2">
                      {stmt.status === 'SUCCESS' ? (
                        <CheckCircle2 className="w-3.5 h-3.5 text-emerald-400 shrink-0 mt-0.5" />
                      ) : (
                        <XCircle className="w-3.5 h-3.5 text-red-400 shrink-0 mt-0.5" />
                      )}
                      <span className="truncate">{stmt.sql}</span>
                    </div>
                    <span className="text-[10px] text-slate-500 shrink-0">
                      {stmt.duration_ms.toFixed(2)}ms
                    </span>
                  </div>
                ))}

                {result.rollback_confirmed && (
                  <div className="mt-4 p-3 bg-emerald-950/30 border border-emerald-500/30 rounded-lg text-emerald-300 flex items-center gap-2">
                    <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
                    <span>
                      Guaranteed Rollback Confirmed: All test transactions were rolled back. Zero changes made to target
                      database.
                    </span>
                  </div>
                )}
              </div>
            )}
          </div>
        </div>

        {/* Modal Footer */}
        <div className="bg-slate-950 px-5 py-3 border-t border-slate-800 flex justify-end">
          <button
            onClick={onClose}
            className="bg-slate-800 hover:bg-slate-700 text-slate-200 px-4 py-1.5 rounded-lg text-xs font-medium transition cursor-pointer"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
};
