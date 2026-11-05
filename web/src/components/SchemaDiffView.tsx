import React, { useState } from 'react';
import { Table as TableIcon, Plus, Minus, Edit3, Key } from 'lucide-react';
import type { DatabaseSchema, SchemaDiff } from '../types/schema';

interface SchemaDiffViewProps {
  diff: SchemaDiff;
  sourceSchema: DatabaseSchema;
  targetSchema: DatabaseSchema;
}

export const SchemaDiffView: React.FC<SchemaDiffViewProps> = ({
  diff,
  sourceSchema,
  targetSchema,
}) => {
  const [filter, setFilter] = useState<'all' | 'modified' | 'added' | 'dropped'>('all');
  const [searchTerm, setSearchTerm] = useState('');

  // Collect all table names across both schemas
  const allTableNames = Array.from(
    new Set([
      ...Object.keys(sourceSchema?.tables || {}),
      ...Object.keys(targetSchema?.tables || {}),
    ])
  ).sort();

  // Map changes by table name
  const changesByTable = diff.changes.reduce<Record<string, typeof diff.changes>>((acc, c) => {
    if (c.table_name) {
      if (!acc[c.table_name]) acc[c.table_name] = [];
      acc[c.table_name].push(c);
    }
    return acc;
  }, {});

  const filteredTables = allTableNames.filter((name) => {
    const changes = changesByTable[name] || [];
    const isAdded = !sourceSchema?.tables?.[name] && !!targetSchema?.tables?.[name];
    const isDropped = !!sourceSchema?.tables?.[name] && !targetSchema?.tables?.[name];
    const isModified = changes.length > 0 && !isAdded && !isDropped;

    if (searchTerm && !name.toLowerCase().includes(searchTerm.toLowerCase())) {
      return false;
    }

    if (filter === 'added') return isAdded;
    if (filter === 'dropped') return isDropped;
    if (filter === 'modified') return isModified;
    return true;
  });

  return (
    <div className="space-y-4">
      {/* Header controls: search & filter buttons */}
      <div className="flex flex-wrap items-center justify-between gap-3 bg-slate-900 p-3 rounded-xl border border-slate-800">
        <div className="flex items-center gap-2">
          <input
            type="text"
            placeholder="Search tables..."
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            className="bg-slate-950 border border-slate-700 rounded-lg px-3 py-1.5 text-xs text-slate-200 placeholder-slate-500 focus:outline-none focus:border-indigo-500 w-48 sm:w-64"
          />
        </div>

        <div className="flex items-center gap-1.5 text-xs">
          {(
            [
              { id: 'all', label: 'All Tables', count: allTableNames.length },
              {
                id: 'modified',
                label: 'Modified',
                count: allTableNames.filter(
                  (n) =>
                    changesByTable[n]?.length > 0 &&
                    sourceSchema?.tables?.[n] &&
                    targetSchema?.tables?.[n]
                ).length,
              },
              { id: 'added', label: 'Added', count: diff.stats.tables_added },
              { id: 'dropped', label: 'Dropped', count: diff.stats.tables_dropped },
            ] as const
          ).map((f) => (
            <button
              key={f.id}
              onClick={() => setFilter(f.id)}
              className={`px-3 py-1 rounded-md font-medium transition cursor-pointer ${
                filter === f.id
                  ? 'bg-indigo-600 text-white shadow'
                  : 'bg-slate-950 text-slate-400 hover:text-slate-200 border border-slate-800'
              }`}
            >
              {f.label} ({f.count})
            </button>
          ))}
        </div>
      </div>

      {/* Table Cards Grid */}
      <div className="space-y-4">
        {filteredTables.map((tableName) => {
          const sTable = sourceSchema?.tables?.[tableName];
          const tTable = targetSchema?.tables?.[tableName];
          const tableChanges = changesByTable[tableName] || [];

          const isAdded = !sTable && !!tTable;
          const isDropped = !!sTable && !tTable;
          const isModified = tableChanges.length > 0 && !isAdded && !isDropped;

          return (
            <div
              key={tableName}
              className={`bg-slate-900 border rounded-xl overflow-hidden transition ${
                isAdded
                  ? 'border-emerald-500/40 shadow-sm shadow-emerald-500/10'
                  : isDropped
                  ? 'border-red-500/40 shadow-sm shadow-red-500/10'
                  : isModified
                  ? 'border-amber-500/40 shadow-sm shadow-amber-500/10'
                  : 'border-slate-800'
              }`}
            >
              {/* Card Header */}
              <div className="bg-slate-950/70 px-4 py-3 border-b border-slate-800 flex items-center justify-between">
                <div className="flex items-center gap-2.5">
                  <TableIcon className="w-4 h-4 text-indigo-400" />
                  <span className="font-mono font-semibold text-slate-100 text-sm">
                    {tableName}
                  </span>
                  <span className="text-xs text-slate-500">
                    ({tTable ? Object.keys(tTable.columns).length : Object.keys(sTable!.columns).length} cols)
                  </span>
                </div>

                <div className="flex items-center gap-2">
                  {isAdded && (
                    <span className="bg-emerald-500/20 text-emerald-300 border border-emerald-500/40 text-[10px] font-bold px-2 py-0.5 rounded uppercase">
                      + Added Table
                    </span>
                  )}
                  {isDropped && (
                    <span className="bg-red-500/20 text-red-300 border border-red-500/40 text-[10px] font-bold px-2 py-0.5 rounded uppercase">
                      - Dropped Table
                    </span>
                  )}
                  {isModified && (
                    <span className="bg-amber-500/20 text-amber-300 border border-amber-500/40 text-[10px] font-bold px-2 py-0.5 rounded uppercase">
                      ~ {tableChanges.length} Changes
                    </span>
                  )}
                  {!isAdded && !isDropped && !isModified && (
                    <span className="bg-slate-800 text-slate-400 text-[10px] font-bold px-2 py-0.5 rounded uppercase">
                      In Sync
                    </span>
                  )}
                </div>
              </div>

              {/* Columns Table */}
              <div className="p-4 overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead>
                    <tr className="text-slate-400 border-b border-slate-800 pb-2">
                      <th className="py-2 px-3 font-semibold">Column</th>
                      <th className="py-2 px-3 font-semibold">Source (Current)</th>
                      <th className="py-2 px-3 font-semibold">Target (Desired)</th>
                      <th className="py-2 px-3 font-semibold">Attributes & Constraints</th>
                      <th className="py-2 px-3 font-semibold text-right">Status</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-800/60 font-mono">
                    {/* Render union of columns */}
                    {Array.from(
                      new Set([
                        ...Object.keys(sTable?.columns || {}),
                        ...Object.keys(tTable?.columns || {}),
                      ])
                    ).map((colName) => {
                      const sCol = sTable?.columns?.[colName];
                      const tCol = tTable?.columns?.[colName];

                      const colAdded = !sCol && !!tCol;
                      const colDropped = !!sCol && !tCol;
                      const colModified =
                        sCol && tCol && (sCol.data_type !== tCol.data_type || sCol.is_nullable !== tCol.is_nullable);

                      const isPk = tCol
                        ? tTable?.primary_key?.columns.includes(colName)
                        : sTable?.primary_key?.columns.includes(colName);

                      const activeCol = tCol || sCol!;

                      return (
                        <tr
                          key={colName}
                          className={`hover:bg-slate-800/30 transition ${
                            colAdded
                              ? 'bg-emerald-950/20 text-emerald-200'
                              : colDropped
                              ? 'bg-red-950/20 text-red-200'
                              : colModified
                              ? 'bg-amber-950/20 text-amber-200'
                              : 'text-slate-300'
                          }`}
                        >
                          <td className="py-2 px-3 font-semibold flex items-center gap-1.5">
                            {isPk && <Key className="w-3 h-3 text-amber-400" />}
                            <span>{colName}</span>
                          </td>

                          <td className="py-2 px-3 text-slate-400">
                            {sCol ? (
                              <span>
                                {sCol.data_type}{' '}
                                {!sCol.is_nullable && <span className="text-red-400 text-[10px]">NOT NULL</span>}
                              </span>
                            ) : (
                              <span className="text-slate-600">-</span>
                            )}
                          </td>

                          <td className="py-2 px-3">
                            {tCol ? (
                              <span>
                                {tCol.data_type}{' '}
                                {!tCol.is_nullable && <span className="text-red-400 text-[10px]">NOT NULL</span>}
                              </span>
                            ) : (
                              <span className="text-slate-600">-</span>
                            )}
                          </td>

                          <td className="py-2 px-3 text-slate-400 text-[11px]">
                            {activeCol.default_value && (
                              <span className="bg-slate-800 px-1.5 py-0.5 rounded mr-1 text-slate-300">
                                def: {activeCol.default_value}
                              </span>
                            )}
                            {activeCol.is_identity && (
                              <span className="bg-indigo-950 text-indigo-300 px-1.5 py-0.5 rounded border border-indigo-500/30">
                                IDENTITY
                              </span>
                            )}
                          </td>

                          <td className="py-2 px-3 text-right">
                            {colAdded && (
                              <span className="inline-flex items-center gap-1 text-[10px] font-bold text-emerald-400 bg-emerald-500/10 px-2 py-0.5 rounded">
                                <Plus className="w-2.5 h-2.5" /> ADDED
                              </span>
                            )}
                            {colDropped && (
                              <span className="inline-flex items-center gap-1 text-[10px] font-bold text-red-400 bg-red-500/10 px-2 py-0.5 rounded">
                                <Minus className="w-2.5 h-2.5" /> DROPPED
                              </span>
                            )}
                            {colModified && (
                              <span className="inline-flex items-center gap-1 text-[10px] font-bold text-amber-400 bg-amber-500/10 px-2 py-0.5 rounded">
                                <Edit3 className="w-2.5 h-2.5" /> ALTERED
                              </span>
                            )}
                            {!colAdded && !colDropped && !colModified && (
                              <span className="text-[10px] text-slate-600">IN SYNC</span>
                            )}
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};
