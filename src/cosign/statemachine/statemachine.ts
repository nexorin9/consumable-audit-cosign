/**
 * 会签状态机
 * 多角色会签状态流转：待提交→科室已确认→医保已会签→财务已复核
 */

export type CosignStatus =
  | 'PENDING'
  | 'DEPT_CONFIRMED'
  | 'INSURANCE_COSIGNED'
  | 'FINANCE_REVIEWED'
  | 'REJECTED'
  | 'APPEAL_SUBMITTED';

export type CosignActor = 'DEPT' | 'INSURANCE' | 'FINANCE' | 'SYSTEM';

export interface StateTransition {
  currentState: CosignStatus;
  action: string;
  actor: CosignActor;
  nextState: CosignStatus;
}

export interface CosignRecord {
  audit_id: string;
  current_state: CosignStatus;
  version: number;
  created_at: number;
  updated_at: number;
  history: StateTransition[];
}

const VALID_TRANSITIONS: StateTransition[] = [
  // 科室确认
  { currentState: 'PENDING', action: 'DEPT_CONFIRM', actor: 'DEPT', nextState: 'DEPT_CONFIRMED' },
  // 医保会签
  { currentState: 'DEPT_CONFIRMED', action: 'INSURANCE_COSIGN', actor: 'INSURANCE', nextState: 'INSURANCE_COSIGNED' },
  // 财务复核
  { currentState: 'INSURANCE_COSIGNED', action: 'FINANCE_REVIEW', actor: 'FINANCE', nextState: 'FINANCE_REVIEWED' },
  // 科室拒绝
  { currentState: 'PENDING', action: 'DEPT_REJECT', actor: 'DEPT', nextState: 'REJECTED' },
  { currentState: 'DEPT_CONFIRMED', action: 'DEPT_REJECT', actor: 'DEPT', nextState: 'REJECTED' },
  // 医保拒绝
  { currentState: 'INSURANCE_COSIGNED', action: 'INSURANCE_REJECT', actor: 'INSURANCE', nextState: 'REJECTED' },
  // 财务拒绝
  { currentState: 'FINANCE_REVIEWED', action: 'FINANCE_REJECT', actor: 'FINANCE', nextState: 'REJECTED' },
  // 申诉提交
  { currentState: 'REJECTED', action: 'SUBMIT_APPEAL', actor: 'DEPT', nextState: 'APPEAL_SUBMITTED' },
  // 申诉处理后回到科室确认
  { currentState: 'APPEAL_SUBMITTED', action: 'INSURANCE_COSIGN', actor: 'INSURANCE', nextState: 'INSURANCE_COSIGNED' },
  { currentState: 'APPEAL_SUBMITTED', action: 'DEPT_CONFIRM', actor: 'DEPT', nextState: 'DEPT_CONFIRMED' },
];

/**
 * 状态转换函数
 */
export function transition(
  currentState: CosignStatus,
  action: string,
  actor: CosignActor
): CosignStatus | null {
  const validTransition = VALID_TRANSITIONS.find(
    (t) => t.currentState === currentState && t.action === action && t.actor === actor
  );
  return validTransition ? validTransition.nextState : null;
}

/**
 * 检查是否可以达到目标状态
 */
export function canReachTarget(currentState: CosignStatus, targetState: CosignStatus): boolean {
  if (currentState === targetState) return true;

  const stateOrder: CosignStatus[] = [
    'PENDING',
    'DEPT_CONFIRMED',
    'INSURANCE_COSIGNED',
    'FINANCE_REVIEWED',
  ];

  const currentIdx = stateOrder.indexOf(currentState);
  const targetIdx = stateOrder.indexOf(targetState);

  // REJECTED 和 APPEAL_SUBMITTED 不是正常流程状态
  if (currentState === 'REJECTED' || currentState === 'APPEAL_SUBMITTED') {
    return targetState === 'DEPT_CONFIRMED' || targetState === 'INSURANCE_COSIGNED';
  }

  return currentIdx >= 0 && targetIdx >= 0 && currentIdx < targetIdx;
}

/**
 * 获取当前状态对应的超时阈值（小时）
 */
export function getTimeoutHours(state: CosignStatus): number {
  switch (state) {
    case 'PENDING':
      return 48;
    case 'DEPT_CONFIRMED':
      return 48;
    case 'INSURANCE_COSIGNED':
      return 72;
    default:
      return 0;
  }
}

/**
 * 检测是否超时
 */
export function isTimedOut(record: CosignRecord, currentTime: number = Date.now()): boolean {
  const timeoutHours = getTimeoutHours(record.current_state);
  if (timeoutHours === 0) return false;

  const elapsedMs = currentTime - record.updated_at;
  const elapsedHours = elapsedMs / (1000 * 60 * 60);

  return elapsedHours >= timeoutHours;
}

/**
 * 创建新的会签记录
 */
export function createCosignRecord(audit_id: string): CosignRecord {
  const now = Date.now();
  return {
    audit_id,
    current_state: 'PENDING',
    version: 1,
    created_at: now,
    updated_at: now,
    history: [],
  };
}

/**
 * 执行状态转换并更新记录
 */
export function applyTransition(
  record: CosignRecord,
  action: string,
  actor: CosignActor
): CosignRecord | null {
  const nextState = transition(record.current_state, action, actor);
  if (!nextState) return null;

  const transitionRecord: StateTransition = {
    currentState: record.current_state,
    action,
    actor,
    nextState,
  };

  return {
    audit_id: record.audit_id,
    current_state: nextState,
    version: record.version + 1,
    created_at: record.created_at,
    updated_at: Date.now(),
    history: [...record.history, transitionRecord],
  };
}