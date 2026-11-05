import React, { useState } from 'react';
import { Key, Link as LinkIcon, Database } from 'lucide-react';
import type { DatabaseSchema, SchemaDiff } from '../types/schema';

interface ErdVisualizerProps {
  diff: SchemaDiff;
  sourceSchema: DatabaseSchema;
  targetSchema: DatabaseSchema;
}

export const ErdVisualizer: React.FC<ErdVisualizerProps> = ({
  diff,
  sourceSchema,
  targetSchema,
}) => {
  const [selectedTable, setSelectedTable] = useState<string | null>(null);

  // Union of all tables
  const allTables = {
    ...(sourceSchema?.tables || {}),
    ...(targetSchema?.tables || {}),
  };

  const tableNames = Object.keys(allTables).sort();

  // Map changes by table
  const changesByTable = diff.changes.reduce<Record<string, typeof diff.changes>>((acc, c) => {
    if (c.table_name) {
      if (!acc[c.table_name]) acc[c.table_name] = [];
      acc[c.table_name].push(c);
    }
    return acc;
  }, {});

  // Collect all foreign key relations across tables
  const relations: Array<{
    id: string;
    fromTable: string;
    fromCol: string;
    toTable: string;
    toCol: string;
  }> = [];

  for (const [tName, table] of Object.entries(allTables)) {
    for (const fk of Object.values(table.foreign_keys || {})) {
      if (fk.foreign_table && allTables[fk.foreign_table]) {
        relations.push({
          id: `${tName}_${fk.name}`,
          fromTable: tName,
          fromCol: fk.columns[0] || 'id',
          toTable: fk.foreign_table,
          toCol: fk.foreign_columns[0] || 'id',
        });
      }
    }
  }

  return (
    <div className="space-y-4">
      {/* Top status bar */}
      <div className="flex items-center justify-between bg-slate-900 border border-slate-800 p-3 rounded-xl text-xs">
        <div className="flex items-center gap-3">
          <Database className="w-4 h-4 text-indigo-400" />
          <span className="font-semibold text-slate-200">
            Entity Relationship Diagram ({tableNames.length} entities, {relations.length} relations)
          </span>
        </div>
        <div className="flex items-center gap-4 text-[11px]">
          <span className="flex items-center gap-1.5">
            <span className="w-2.5 h-2.5 rounded-full bg-emerald-500"></span> Added
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2.5 h-2.5 rounded-full bg-amber-500"></span> Modified
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2.5 h-2.5 rounded-full bg-red-500"></span> Dropped
          </span>
          <span className="flex items-center gap-1.5">
            <span className="w-2.5 h-2.5 rounded-full bg-slate-500"></span> In Sync
          </span>
        </div>
      </div>

      {/* ERD Canvas Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 p-4 bg-slate-950/60 rounded-xl border border-slate-800/80 min-h-[400px]">
        {tableNames.map((name) => {
          const sTable = sourceSchema?.tables?.[name];
          const tTable = targetSchema?.tables?.[name];
          const activeTable = tTable || sTable!;
          const changes = changesByTable[name] || [];

          const isAdded = !sTable && !!tTable;
          const isDropped = !tTable && !!sTable;
          const isModified = changes.length > 0 && !isAdded && !isDropped;

          const borderClass = isAdded
            ? 'border-emerald-500/60 shadow-md shadow-emerald-500/10 ring-1 ring-emerald-500/30'
            : isDropped
            ? 'border-red-500/60 shadow-md shadow-red-500/10 ring-1 ring-red-500/30 opacity-75'
            : isModified
            ? 'border-amber-500/60 shadow-md shadow-amber-500/10 ring-1 ring-amber-500/30'
            : 'border-slate-800';

          const headerBg = isAdded
            ? 'bg-emerald-950/50'
            : isDropped
            ? 'bg-red-950/50'
            : isModified
            ? 'bg-amber-950/50'
            : 'bg-slate-900';

          const isSelected = selectedTable === name;

          return (
            <div
              key={name}
              onClick={() => setSelectedTable(isSelected ? null : name)}
              className={`bg-slate-900 border rounded-xl overflow-hidden cursor-pointer transition-all duration-200 ${borderClass} ${
                isSelected ? 'scale-[1.02] ring-2 ring-indigo-500' : 'hover:border-slate-700'
              }`}
            >
              {/* Header */}
              <div className={`${headerBg} px-3 py-2.5 border-b border-slate-800 flex items-center justify-between`}>
                <div className="flex items-center gap-2">
                  <span className="font-mono font-bold text-slate-100 text-xs">
                    {activeTable.name}
                  </span>
                </div>
                <div className="flex items-center gap-1.5">
                  {isAdded && (
                    <span className="bg-emerald-500/30 text-emerald-300 text-[10px] px-1.5 py-0.5 rounded font-bold uppercase">
                      + Added
                    </span>
                  )}
                  {isDropped && (
                    <span className="bg-red-500/30 text-red-300 text-[10px] px-1.5 py-0.5 rounded font-bold uppercase">
                      - Dropped
                    </span>
                  )}
                  {isModified && (
                    <span className="bg-amber-500/30 text-amber-300 text-[10px] px-1.5 py-0.5 rounded font-bold uppercase">
                      ~ Altered
                    </span>
                  )}
                </div>
              </div>

              {/* Columns List */}
              <div className="p-2 space-y-1 font-mono text-[11px] max-h-56 overflow-y-auto">
                {Object.values(activeTable.columns || {}).map((col) => {
                  const isPk = activeTable.primary_key?.columns.includes(col.name);
                  const isFk = Object.values(activeTable.foreign_keys || {}).some((fk) =>
                    fk.columns.includes(col.name)
                  );

                  return (
                    <div
                      key={col.name}
                      className="flex items-center justify-between px-2 py-1 rounded bg-slate-950/50 hover:bg-slate-800/40 transition"
                    >
                      <div className="flex items-center gap-1.5">
                        {isPk && <Key className="w-3 h-3 text-amber-400 shrink-0" />}
                        {isFk && <LinkIcon className="w-3 h-3 text-indigo-400 shrink-0" />}
                        <span className={`font-medium ${isPk ? 'text-amber-300' : 'text-slate-200'}`}>
                          {col.name}
                        </span>
                      </div>
                      <span className="text-slate-500 text-[10px]">{col.data_type}</span>
                    </div>
                  );
                })}
              </div>

              {/* Foreign Key references summary */}
              {Object.keys(activeTable.foreign_keys || {}).length > 0 && (
                <div className="bg-slate-950 px-3 py-1.5 border-t border-slate-800/80 text-[10px] text-indigo-300 flex items-center gap-1">
                  <LinkIcon className="w-2.5 h-2.5 shrink-0" />
                  <span>
                    Refs:{' '}
                    {Object.values(activeTable.foreign_keys)
                      .map((fk) => `${fk.foreign_table}`)
                      .join(', ')}
                  </span>
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
};
