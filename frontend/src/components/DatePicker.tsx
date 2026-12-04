import React, { useEffect, useRef, useState } from 'react';

interface DatePickerProps {
  value: string; // YYYY-MM-DD or ''
  onChange: (next: string) => void;
  placeholder?: string;
  clearable?: boolean;
  align?: 'left' | 'right' | 'auto';
  className?: string;
}

const WEEKDAYS = ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa'];
const MONTHS = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function toISODate(y: number, mZeroIndexed: number, d: number): string {
  return `${y}-${pad2(mZeroIndexed + 1)}-${pad2(d)}`;
}

function formatReadable(iso: string): string {
  if (!iso) return '';
  const parts = iso.split('-');
  if (parts.length !== 3) return iso;
  const [y, m, d] = parts;
  const monthIdx = parseInt(m, 10) - 1;
  const shortMonth = MONTHS[monthIdx]?.slice(0, 3) || m;
  return `${d} ${shortMonth} ${y}`;
}

export const DatePicker: React.FC<DatePickerProps> = ({
  value,
  onChange,
  placeholder = 'Select date',
  clearable = false,
  align = 'auto',
  className = '',
}) => {
  const [open, setOpen] = useState(false);
  const [autoAlignRight, setAutoAlignRight] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);

  const today = new Date();
  const todayISO = toISODate(today.getFullYear(), today.getMonth(), today.getDate());

  const initialDate = (() => {
    if (value) {
      const [y, m] = value.split('-').map((n) => parseInt(n, 10));
      if (!Number.isNaN(y) && !Number.isNaN(m)) {
        return { year: y, month: m - 1 };
      }
    }
    return { year: today.getFullYear(), month: today.getMonth() };
  })();

  const [viewYear, setViewYear] = useState(initialDate.year);
  const [viewMonth, setViewMonth] = useState(initialDate.month);

  useEffect(() => {
    if (value) {
      const [y, m] = value.split('-').map((n) => parseInt(n, 10));
      if (!Number.isNaN(y) && !Number.isNaN(m)) {
        setViewYear(y);
        setViewMonth(m - 1);
      }
    }
  }, [value]);

  useEffect(() => {
    if (!open) return;
    if (align === 'auto' && containerRef.current) {
      const rect = containerRef.current.getBoundingClientRect();
      // 288px (w-72) + 16px margin
      setAutoAlignRight(rect.left + 304 > window.innerWidth);
    }
    function handleOutside(e: MouseEvent) {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    }
    document.addEventListener('mousedown', handleOutside);
    return () => document.removeEventListener('mousedown', handleOutside);
  }, [open, align]);

  function prevMonth() {
    if (viewMonth === 0) {
      setViewYear((y) => y - 1);
      setViewMonth(11);
    } else {
      setViewMonth((m) => m - 1);
    }
  }

  function nextMonth() {
    if (viewMonth === 11) {
      setViewYear((y) => y + 1);
      setViewMonth(0);
    } else {
      setViewMonth((m) => m + 1);
    }
  }

  const firstWeekday = new Date(viewYear, viewMonth, 1).getDay();
  const daysInMonth = new Date(viewYear, viewMonth + 1, 0).getDate();
  const alignRight = align === 'right' || (align === 'auto' && autoAlignRight);

  return (
    <div ref={containerRef} className={`relative ${className}`}>
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        className="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 focus:border-indigo-500 text-xs text-left transition-colors"
      >
        <span className="flex items-center gap-2 min-w-0">
          <span className="material-symbols-outlined text-[16px] text-indigo-400 shrink-0">
            calendar_month
          </span>
          <span className={`truncate ${value ? 'text-white font-medium' : 'text-slate-500'}`}>
            {value ? formatReadable(value) : placeholder}
          </span>
        </span>
        {clearable && value ? (
          <span
            role="button"
            tabIndex={-1}
            title="Clear date"
            onClick={(e) => {
              e.stopPropagation();
              onChange('');
              setOpen(false);
            }}
            className="text-slate-400 hover:text-white px-0.5"
          >
            ✕
          </span>
        ) : (
          <span className="material-symbols-outlined text-[16px] text-slate-500 shrink-0">
            expand_more
          </span>
        )}
      </button>

      {open && (
        <div
          className={`absolute z-50 mt-1.5 w-72 ${
            alignRight ? 'right-0' : 'left-0'
          } rounded-2xl bg-[#0d1017] border border-slate-700/90 shadow-2xl p-3.5 space-y-3`}
        >
          <div className="flex items-center justify-between">
            <button
              type="button"
              onClick={prevMonth}
              className="p-1.5 rounded-lg hover:bg-slate-800 text-slate-300"
            >
              <span className="material-symbols-outlined text-[18px]">chevron_left</span>
            </button>
            <div className="text-xs font-bold text-white">
              {MONTHS[viewMonth]} {viewYear}
            </div>
            <button
              type="button"
              onClick={nextMonth}
              className="p-1.5 rounded-lg hover:bg-slate-800 text-slate-300"
            >
              <span className="material-symbols-outlined text-[18px]">chevron_right</span>
            </button>
          </div>

          <div className="grid grid-cols-7 gap-1 text-center">
            {WEEKDAYS.map((wd) => (
              <div key={wd} className="text-[10px] font-semibold uppercase text-slate-500 py-1">
                {wd}
              </div>
            ))}
            {Array.from({ length: firstWeekday }, (_, i) => (
              <div key={`empty-${i}`} />
            ))}
            {Array.from({ length: daysInMonth }, (_, i) => {
              const day = i + 1;
              const iso = toISODate(viewYear, viewMonth, day);
              const isSelected = value === iso;
              const isToday = todayISO === iso;
              return (
                <button
                  key={iso}
                  type="button"
                  onClick={() => {
                    onChange(iso);
                    setOpen(false);
                  }}
                  className={`h-8 rounded-lg text-xs font-medium transition-colors ${
                    isSelected
                      ? 'bg-indigo-600 text-white font-bold shadow-sm shadow-indigo-600/30'
                      : isToday
                      ? 'bg-indigo-500/15 text-indigo-300 border border-indigo-500/40 hover:bg-indigo-500/25'
                      : 'text-slate-200 hover:bg-[#121622]'
                  }`}
                >
                  {day}
                </button>
              );
            })}
          </div>

          <div className="flex items-center justify-between pt-2 border-t border-slate-800">
            <button
              type="button"
              onClick={() => {
                onChange(todayISO);
                setOpen(false);
              }}
              className="px-2.5 py-1 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-[11px] font-semibold text-indigo-300"
            >
              Today
            </button>
            {clearable && value && (
              <button
                type="button"
                onClick={() => {
                  onChange('');
                  setOpen(false);
                }}
                className="px-2.5 py-1 rounded-lg text-[11px] font-semibold text-slate-400 hover:text-white hover:bg-slate-800"
              >
                Clear
              </button>
            )}
          </div>
        </div>
      )}
    </div>
  );
};
