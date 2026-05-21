/**
 * 会签 API 路由
 * 支持会签状态查询、状态转换、历史记录
 */

import express, { Request, Response, NextFunction } from 'express';
import { CosignRecord, CosignStatus, CosignActor, createCosignRecord, applyTransition, isTimedOut } from './statemachine/statemachine';
import { isPilotDept, shouldEnableCosign, getPilotConfig, loadConfigFromEnv } from './pilot';

// 加载环境变量配置
loadConfigFromEnv();
const cosignRecords: Map<string, CosignRecord> = new Map();

// API router
const router = express.Router();

// 辅助函数：解析 actor
function parseActor(actorStr: string): CosignActor | null {
  const validActors: CosignActor[] = ['DEPT', 'INSURANCE', 'FINANCE', 'SYSTEM'];
  return validActors.includes(actorStr as CosignActor) ? actorStr as CosignActor : null;
}

// 辅助函数：发送错误响应
function sendError(res: Response, statusCode: number, message: string) {
  res.status(statusCode).json({ error: message });
}

// === GET /cosign/:audit_id - 查询会签状态 ===
router.get('/:audit_id', (req: Request, res: Response) => {
  const { audit_id } = req.params;
  const record = cosignRecords.get(audit_id);

  if (!record) {
    sendError(res, 404, `Cosign record not found: ${audit_id}`);
    return;
  }

  // 检查是否超时
  const timedOut = isTimedOut(record);

  res.json({
    audit_id: record.audit_id,
    current_state: record.current_state,
    version: record.version,
    created_at: record.created_at,
    updated_at: record.updated_at,
    timed_out: timedOut,
  });
});

// === POST /cosign/:audit_id/transition - 状态转换 ===
router.post('/:audit_id/transition', (req: Request, res: Response) => {
  const { audit_id } = req.params;
  const { action, actor } = req.body as { action?: string; actor?: string };

  if (!action || !actor) {
    sendError(res, 400, 'Missing required fields: action and actor');
    return;
  }

  const parsedActor = parseActor(actor);
  if (!parsedActor) {
    sendError(res, 400, `Invalid actor: ${actor}. Must be one of: DEPT, INSURANCE, FINANCE, SYSTEM`);
    return;
  }

  const record = cosignRecords.get(audit_id);
  if (!record) {
    sendError(res, 404, `Cosign record not found: ${audit_id}`);
    return;
  }

  const newRecord = applyTransition(record, action, parsedActor);
  if (!newRecord) {
    sendError(res, 400, `Invalid transition: action=${action}, actor=${actor} from state=${record.current_state}`);
    return;
  }

  cosignRecords.set(audit_id, newRecord);

  res.json({
    success: true,
    audit_id: newRecord.audit_id,
    previous_state: record.current_state,
    current_state: newRecord.current_state,
    version: newRecord.version,
    updated_at: newRecord.updated_at,
  });
});

// === GET /cosign/:audit_id/history - 获取状态变更历史 ===
router.get('/:audit_id/history', (req: Request, res: Response) => {
  const { audit_id } = req.params;
  const record = cosignRecords.get(audit_id);

  if (!record) {
    sendError(res, 404, `Cosign record not found: ${audit_id}`);
    return;
  }

  res.json({
    audit_id: record.audit_id,
    current_state: record.current_state,
    version: record.version,
    history: record.history,
    created_at: record.created_at,
    updated_at: record.updated_at,
  });
});

// === GET /cosign - 列表查询（支持分页与状态筛选） ===
router.get('/', (req: Request, res: Response) => {
  const { state, page = '1', limit = '10' } = req.query;

  let records = Array.from(cosignRecords.values());

  // 按状态筛选
  if (state && typeof state === 'string') {
    const states = state.split(',') as CosignStatus[];
    records = records.filter(r => states.includes(r.current_state));
  }

  // 排序（按 updated_at 降序）
  records.sort((a, b) => b.updated_at - a.updated_at);

  // 分页
  const pageNum = parseInt(page as string, 10);
  const limitNum = parseInt(limit as string, 10);
  const startIndex = (pageNum - 1) * limitNum;
  const endIndex = startIndex + limitNum;
  const paginatedRecords = records.slice(startIndex, endIndex);

  // 检查超时状态
  const recordsWithTimeout = paginatedRecords.map(r => ({
    ...r,
    timed_out: isTimedOut(r),
  }));

  res.json({
    total: records.length,
    page: pageNum,
    limit: limitNum,
    total_pages: Math.ceil(records.length / limitNum),
    records: recordsWithTimeout,
  });
});

// === GET /cosign/pilot-status - 获取试点模式状态 ===
router.get('/pilot-status', (_req: Request, res: Response) => {
  const config = getPilotConfig();
  res.json({
    pilot_mode_enabled: config.enabled,
    pilot_dept_ids: config.pilot_dept_ids,
    description: config.enabled && config.pilot_dept_ids.length > 0
      ? `当前有 ${config.pilot_dept_ids.length} 个试点科室启用会签流程`
      : config.enabled
        ? '所有科室均启用会签流程'
        : '试点模式已禁用，所有科室均启用会签流程',
  });
});

// === GET /cosign/pilot-depts - 获取非试点科室列表 ===
router.get('/pilot-depts', (_req: Request, res: Response) => {
  const config = getPilotConfig();
  if (!config.enabled || config.pilot_dept_ids.length === 0) {
    res.json({ pilot_depts: [], message: '所有科室均启用会签流程' });
  } else {
    res.json({
      pilot_depts: config.pilot_dept_ids,
      message: `以下科室启用会签流程: ${config.pilot_dept_ids.join(', ')}`,
    });
  }
});

// === POST /cosign - 创建新会签单 ===
router.post('/', (req: Request, res: Response) => {
  const { audit_id, dept_id } = req.body as { audit_id?: string; dept_id?: string };

  if (!audit_id) {
    sendError(res, 400, 'Missing required field: audit_id');
    return;
  }

  // 科室试点模式检查
  if (dept_id && !shouldEnableCosign(dept_id)) {
    sendError(res, 403, `科室 ${dept_id} 未启用会签流程（试点模式）`);
    return;
  }

  if (cosignRecords.has(audit_id)) {
    sendError(res, 409, `Cosign record already exists: ${audit_id}`);
    return;
  }

  const record = createCosignRecord(audit_id);
  cosignRecords.set(audit_id, record);

  res.status(201).json({
    success: true,
    record,
  });
});

// === POST /cosign/appeals - 申诉提交（补充） ===
router.post('/appeals', (req: Request, res: Response) => {
  const { audit_id, appeal_reason, attachment_urls } = req.body as {
    audit_id?: string;
    appeal_reason?: string;
    attachment_urls?: string[];
  };

  if (!audit_id || !appeal_reason) {
    sendError(res, 400, 'Missing required fields: audit_id and appeal_reason');
    return;
  }

  const record = cosignRecords.get(audit_id);
  if (!record) {
    sendError(res, 404, `Cosign record not found: ${audit_id}`);
    return;
  }

  // 申诉只能从 REJECTED 状态提交
  if (record.current_state !== 'REJECTED') {
    sendError(res, 400, `Appeal can only be submitted from REJECTED state, current state: ${record.current_state}`);
    return;
  }

  const newRecord = applyTransition(record, 'SUBMIT_APPEAL', 'DEPT');
  if (!newRecord) {
    sendError(res, 400, 'Failed to submit appeal');
    return;
  }

  cosignRecords.set(audit_id, newRecord);

  res.status(201).json({
    success: true,
    record: newRecord,
    appeal_reason,
    attachment_urls: attachment_urls || [],
  });
});

// === GET /cosign/appeals - 查询申诉列表 ===
router.get('/appeals', (_req: Request, res: Response) => {
  const appeals = Array.from(cosignRecords.values())
    .filter(r => r.current_state === 'APPEAL_SUBMITTED')
    .map(r => ({
      audit_id: r.audit_id,
      current_state: r.current_state,
      created_at: r.created_at,
      updated_at: r.updated_at,
      history: r.history,
    }));

  res.json({
    total: appeals.length,
    appeals,
  });
});

// === DELETE /cosign/:audit_id - 删除会签记录（开发调试用） ===
router.delete('/:audit_id', (req: Request, res: Response) => {
  const { audit_id } = req.params;

  if (!cosignRecords.has(audit_id)) {
    sendError(res, 404, `Cosign record not found: ${audit_id}`);
    return;
  }

  cosignRecords.delete(audit_id);

  res.json({
    success: true,
    message: `Cosign record deleted: ${audit_id}`,
  });
});

// 导出 router 和 store（用于测试）
export { router, cosignRecords };