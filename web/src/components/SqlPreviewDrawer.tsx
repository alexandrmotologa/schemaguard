import React, { useState } from 'react';
import Editor from '@monaco-editor/react';
import { Copy, Download, Check, Play, ShieldAlert, ArrowLeftRight } from 'lucide-react';

interface SqlPreviewDrawerProps {
  forwardSQL: string;
  rollbackSQL: string;
  onOpenDryRun: () => void;
}

export const SqlPreviewDrawer: React.FC<SqlPreviewDrawerProps> = ({
  forwardSQL,
  rollbackSQL,
  onOpenDryRun,
}) => {
  const [activeTab, setActiveTab] = useState<'forward' | 'rollback'>('forward');
  const [copied, setCopied] = useState<boolean>(false);

  const currentSQL = activeTab === 'forward' ? forwardSQL : rollbackSQL;

  const handleCopy = () => {
    navigator.clipboard.writeText(currentSQL);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const handleDownload = () => {
    const filename = activeTab === 'forward' ? 'migration_forward.sql' : 'migration_rollback.sql';
    const blob = new Blob([currentSQL], { type: 'text/sql' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    URL.revokeObjectURL(url);
  };

  return (
    <div className="bg-slate-900 border border-slate-800 rounded-xl overflow-hidden flex flex-col h-[560px]">
      {/* Editor Header Bar */}
      <div className="bg-slate-950 px-4 py-2.5 border-b border-slate-800 flex flex-wrap items-center justify-between gap-3">
        {/* Tab Buttons */}
        <div className="flex bg-slate-900 p-1 rounded-lg border border-slate-800 text-xs">
          <button
            onClick={() => setActiveTab('forward')}
            className={`px-3 py-1.5 rounded-md font-medium transition cursor-pointer flex items-center gap-1.5 ${
              activeTab === 'forward'
                ? 'bg-indigo-600 text-white shadow'
                : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            Forward Migration SQL
          </button>
          <button
            onClick={() => setActiveTab('rollback')}
            className={`px-3 py-1.5 rounded-md font-medium transition cursor-pointer flex items-center gap-1.5 ${
              activeTab === 'rollback'
                ? 'bg-amber-600 text-white shadow'
                : 'text-slate-400 hover:text-slate-200'
            }`}
          >
            <ArrowLeftRight className="w-3 h-3" />
            Inverse Rollback SQL
          </button>
        </div>

        {/* Action Buttons */}
        <div className="flex items-center gap-2">
          <button
            onClick={handleCopy}
            className="flex items-center gap-1.5 bg-slate-900 hover:bg-slate-800 text-slate-200 border border-slate-700 px-3 py-1.5 rounded-lg text-xs font-medium transition cursor-pointer"
          >
            {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
            {copied ? 'Copied!' : 'Copy SQL'}
          </button>

          <button
            onClick={handleDownload}
            className="flex items-center gap-1.5 bg-slate-900 hover:bg-slate-800 text-slate-200 border border-slate-700 px-3 py-1.5 rounded-lg text-xs font-medium transition cursor-pointer"
          >
            <Download className="w-3.5 h-3.5" />
            Download .sql
          </button>

          <button
            onClick={onOpenDryRun}
            className="flex items-center gap-1.5 bg-emerald-600 hover:bg-emerald-700 text-white px-3 py-1.5 rounded-lg text-xs font-semibold shadow transition cursor-pointer"
          >
            <Play className="w-3.5 h-3.5 fill-current" />
            Dry-Run Sandbox
          </button>
        </div>
      </div>

      {/* Warning banner if rollback tab is selected */}
      {activeTab === 'rollback' && (
        <div className="bg-amber-950/40 border-b border-amber-500/20 px-4 py-2 text-xs text-amber-300 flex items-center gap-2">
          <ShieldAlert className="w-4 h-4 text-amber-400 shrink-0" />
          <span>
            Inverse rollback mathematically reverses table, column, and constraint additions. If data was permanently
            dropped during forward execution, restore data from cold backup.
          </span>
        </div>
      )}

      {/* Monaco Code Editor */}
      <div className="flex-1 w-full bg-[#1e1e1e]">
        <Editor
          height="100%"
          language="sql"
          theme="vs-dark"
          value={currentSQL}
          options={{
            readOnly: true,
            minimap: { enabled: false },
            fontSize: 12,
            fontFamily: 'Consolas, monospace',
            scrollBeyondLastLine: false,
            wordWrap: 'on',
            lineNumbers: 'on',
            renderWhitespace: 'selection',
          }}
        />
      </div>
    </div>
  );
};
