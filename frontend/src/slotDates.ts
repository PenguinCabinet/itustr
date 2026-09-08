export function isoDateOffset(offset: number): string {
  const d = new Date(); d.setDate(d.getDate() + offset);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

export function slotDates(date: string, startTime: string, endDate: string, endTime: string, allDay: boolean) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(date) || !Number.isFinite(Date.parse(`${date}T00:00:00`))) throw new Error('開始日を指定してください');
  if (allDay) {
    if (new Date(`${date}T12:00:00Z`).toISOString().slice(0, 10) !== date) throw new Error('指定した日付が存在しません');
    const next = new Date(`${date}T12:00:00Z`); next.setUTCDate(next.getUTCDate() + 1);
    return { kind: 31922, startDate: date, endDate: next.toISOString().slice(0, 10), start: 0, end: 0, timeZone: '', label: `${date} 終日` };
  }
  const parseLocal = (day: string, time: string) => {
    const d = new Date(`${day}T${time}:00`);
    const check = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}T${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
    if (!Number.isFinite(d.getTime()) || check !== `${day}T${time}`) throw new Error('指定した日時が存在しません。日付と時刻を確認してください');
    return Math.floor(d.getTime() / 1000);
  };
  const start = parseLocal(date, startTime), end = parseLocal(endDate, endTime);
  if (end <= start || end - start > 366 * 86400) throw new Error('終了日時を開始日時より後、366日以内で指定してください');
  const timeZone = Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  return { kind: 31923, start, end, startDate: '', endDate: '', timeZone, label: `${date} ${startTime} ～ ${endDate} ${endTime} (${timeZone})` };
}
