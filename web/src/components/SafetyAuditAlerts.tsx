import React from 'react';
import { AlertTriangle, ShieldAlert, AlertCircle, CheckCircle2, ArrowRight } from 'lucide-react';
import type { SchemaDiff, SchemaChange } from '../types/schema';

interface SafetyAuditAlertsProps {
  diff: SchemaDiff;
}

export const SafetyAuditAlerts: React.FC<SafetyAuditAlertsProps> = ({ diff }) => {
  const { stats, changes } = diff;

  const criticalChanges = changes.filter((c) => c.severity === 'CRITICAL');
  const highLockChanges = changes.filter((c) => c.severity === 'HIGH_LOCK');
  const warningChanges = changes.filter((c) => c.severity === 'WARNING');
  const safeChanges = changes.filter((c) => c.severity === 'SAFE');

  return (
    <div className="space-y-6">
      {/* 4 Stat Overview Cards */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
        {/* Critical */}
        <div className="bg-red-950/30 border border-red-500/30 rounded-xl p-4 flex items-center gap-3">
          <div className="w-10 h-10 rounded-lg bg-red-500/20 text-red-400 flex items-center justify-center shrink-0">
            <ShieldAlert className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-bold text-red-400">{stats.critical_count}</div>
            <div className="text-xs text-red-300 font-medium">Critical Data Loss</div>
          </div>
        </div>

        {/* High Lock */}
        <div className="bg-amber-950/30 border border-amber-500/30 rounded-xl p-4 flex items-center gap-3">
          <div className="w-10 h-10 rounded-lg bg-amber-500/20 text-amber-400 flex items-center justify-center shrink-0">
            <AlertTriangle className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-bold text-amber-400">{stats.high_lock_count}</div>
            <div className="text-xs text-amber-300 font-medium">Table Lock Hazards</div>
          </div>
        </div>

        {/* Warning */}
        <div className="bg-yellow-950/30 border border-yellow-500/30 rounded-xl p-4 flex items-center gap-3">
          <div className="w-10 h-10 rounded-lg bg-yellow-500/20 text-yellow-400 flex items-center justify-center shrink-0">
            <AlertCircle className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-bold text-yellow-400">{stats.warning_count}</div>
            <div className="text-xs text-yellow-300 font-medium">Warnings / Perf</div>
          </div>
        </div>

        {/* Safe */}
        <div className="bg-emerald-950/30 border border-emerald-500/30 rounded-xl p-4 flex items-center gap-3">
          <div className="w-10 h-10 rounded-lg bg-emerald-500/20 text-emerald-400 flex items-center justify-center shrink-0">
            <CheckCircle2 className="w-5 h-5" />
          </div>
          <div>
            <div className="text-2xl font-bold text-emerald-400">{stats.safe_count}</div>
            <div className="text-xs text-emerald-300 font-medium">Safe Operations</div>
          </div>
        </div>
      </div>

      {/* Critical Hazards Section */}
      {criticalChanges.length > 0 && (
        <div className="space-y-3">
          <h3 className="text-sm font-semibold text-red-400 flex items-center gap-2">
            <ShieldAlert className="w-4 h-4" />
            Critical Hazards: Permanent Data Loss Detected ({criticalChanges.length})
          </h3>
          <div className="space-y-3">
            {criticalChanges.map((c) => (
              <HazardCard key={c.id} change={c} />
            ))}
          </div>
        </div>
      )}

      {/* High Lock Section */}
      {highLockChanges.length > 0 && (
        <div className="space-y-3">
          <h3 className="text-sm font-semibold text-amber-400 flex items-center gap-2">
            <AlertTriangle className="w-4 h-4" />
            Table-Locking DDL Operations ({highLockChanges.length})
          </h3>
          <div className="space-y-3">
            {highLockChanges.map((c) => (
              <HazardCard key={c.id} change={c} />
            ))}
          </div>
        </div>
      )}

      {/* Warnings Section */}
      {warningChanges.length > 0 && (
        <div className="space-y-3">
          <h3 className="text-sm font-semibold text-yellow-400 flex items-center gap-2">
            <AlertCircle className="w-4 h-4" />
            Operational & Integrity Warnings ({warningChanges.length})
          </h3>
          <div className="space-y-3">
            {warningChanges.map((c) => (
              <HazardCard key={c.id} change={c} />
            ))}
          </div>
        </div>
      )}

      {/* Safe Operations Section */}
      {safeChanges.length > 0 && (
        <div className="space-y-3">
          <h3 className="text-sm font-semibold text-emerald-400 flex items-center gap-2">
            <CheckCircle2 className="w-4 h-4" />
            Zero-Downtime Safe Evolutions ({safeChanges.length})
          </h3>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {safeChanges.map((c) => (
              <div
                key={c.id}
                className="bg-slate-900/60 border border-emerald-500/20 rounded-lg p-3 text-xs"
              >
                <div className="flex items-center justify-between font-mono font-medium text-slate-200">
                  <span>{c.description}</span>
                  <span className="text-[10px] bg-emerald-950 text-emerald-400 px-2 py-0.5 rounded border border-emerald-500/30 uppercase font-semibold">
                    {c.action}
                  </span>
                </div>
                <div className="mt-1 text-slate-400">{c.hazard_reason}</div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};

interface HazardCardProps {
  change: SchemaChange;
}

const HazardCard: React.FC<HazardCardProps> = ({ change }) => {
  const isCritical = change.severity === 'CRITICAL';
  const borderColor = isCritical ? 'border-red-500/40' : 'border-amber-500/40';
  const bgBadge = isCritical ? 'bg-red-500/20 text-red-300 border-red-500/40' : 'bg-amber-500/20 text-amber-300 border-amber-500/40';

  return (
    <div className={`bg-slate-900 border ${borderColor} rounded-xl p-4 text-xs space-y-2.5`}>
      <div className="flex items-center justify-between">
        <div className="font-semibold text-slate-100 flex items-center gap-2 text-sm">
          <span>{change.description}</span>
        </div>
        <span className={`px-2.5 py-0.5 rounded-full text-[10px] font-bold uppercase tracking-wider border ${bgBadge}`}>
          {change.severity}
        </span>
      </div>

      <div className="text-slate-300">
        <span className="font-semibold text-slate-400">Risk Assessment: </span>
        {change.hazard_reason}
      </div>

      {change.remediation && (
        <div className="bg-slate-950/80 rounded-lg p-3 border border-slate-800 text-slate-300 flex items-start gap-2">
          <ArrowRight className="w-4 h-4 text-indigo-400 shrink-0 mt-0.5" />
          <div>
            <span className="font-semibold text-indigo-300">Remediation Recipe: </span>
            {change.remediation}
          </div>
        </div>
      )}
    </div>
  );
};
