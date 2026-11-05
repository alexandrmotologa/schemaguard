import React, { useState } from 'react';
import { Key, Link as LinkIcon, Database, Search } from 'lucide-react';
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
  const [searchTerm, setSearchTerm] = useState('');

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

  const filteredTableNames = tableNames.filter((n) =>
    n.toLowerCase().includes(searchTerm.toLowerCase())
  );

  return (
    <div className="space-y-4">
      {/* Top status bar & search */}
      <div className="flex flex-wrap items-center justify-between gap-3 bg-slate-900 border border-slate-800 p-3 rounded-xl text-xs">
        <div className="flex items-center gap-3">
          <Database className="w-4 h-4 text-indigo-400" />
          <span className="font-semibold text-slate-200">
            Interactive ERD ({tableNames.length} tables, {relations.length} relations)
          </span>
          <div className="relative">
            <Search className="w-3.5 h-3.5 text-slate-500 absolute left-2.5 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              placeholder="Filter diagram..."
              value={searchTerm}
              onChange={(e) => setSearchTerm(e.target.value)}
              className="bg-slate-950 border border-slate-700 rounded-md pl-8 pr-3 py-1 text-xs text-slate-200 focus:outline-none focus:border-indigo-500 w-36 sm:w-48"
            />
          </div>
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

      {/* Relations Summary Pill List */}
      {relations.length > 0 && (
        <div className="flex flex-wrap gap-2 text-xs">
          {relations.map((rel) => {
            const isHighlighted =
              selectedTable === rel.fromTable || selectedTable === rel.toTable;
            return (
              <button
                key={rel.id}
                onClick={() =>
                  setSelectedTable(selectedTable === rel.fromTable ? null : rel.fromTable)
                }
                className={`px-2.5 py-1 rounded-lg border text-[11px] font-mono transition flex items-center gap-1.5 cursor-pointer ${
                  isHighlighted
                    ? 'bg-indigo-600/30 border-indigo-400 text-indigo-200 shadow'
                    : 'bg-slate-900 border-slate-800 text-slate-400 hover:border-slate-700'
                }`}
              >
                <LinkIcon className="w-3 h-3 text-indigo-400" />
                <span>
                  {rel.fromTable}.{rel.fromCol} → {rel.toTable}.{rel.toCol}
                </span>
              </button>
            );
          })}
        </div>
      )}

      {/* ERD Canvas Grid */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6 p-4 bg-slate-950/60 rounded-xl border border-slate-800/80 min-h-[400px]">
        {filteredTableNames.map((name) => {
          const sTable = sourceSchema?.tables?.[name];
          const tTable = targetSchema?.tables?.[name];
          const activeTable = tTable || sTable!;
          const changes = changesByTable[name] || [];

          const isAdded = !sTable && !!tTable;
          const isDropped = !tTable && !!sTable;
          const isModified = changes.length > 0 && !isAdded && !isDropped;

          const isConnected =
            selectedTable !== null &&
            (name === selectedTable ||
              relations.some(
                (r) =>
                  (r.fromTable === selectedTable && r.toTable === name) ||
                  (r.toTable === selectedTable && r.fromTable === name)
              ));

          const isDimmed = selectedTable !== null && !isConnected;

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
                isSelected
                  ? 'scale-[1.02] ring-2 ring-indigo-500 shadow-xl'
                  : isConnected
                  ? 'ring-1 ring-indigo-400'
                  : isDimmed
                  ? 'opacity-40'
                  : 'hover:border-slate-700'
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
