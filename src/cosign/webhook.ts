/**
 * 企业微信 Webhook 通知模块
 * 支持会签状态变更时推送消息卡片
 */

export interface WebhookPayload {
  msgtype: 'markdown' | 'text';
  markdown?: {
    content: string;
  };
  text?: {
    content: string;
    mentioned_list?: string[];
  };
}

export interface CosignNotification {
  audit_id: string;
  dept_name: string;
  current_state: string;
  previous_state: string;
  action: string;
  actor: string;
  next_action_link: string;
}

export interface WebhookConfig {
  webhook_url: string;
  timeout_ms: number;
  max_retries: number;
}

// 状态展示映射（中文化）
const STATE_LABELS: Record<string, string> = {
  PENDING: '待提交',
  DEPT_CONFIRMED: '科室已确认',
  INSURANCE_COSIGNED: '医保已会签',
  FINANCE_REVIEWED: '财务已复核',
  REJECTED: '已拒绝',
  APPEAL_SUBMITTED: '申诉已提交',
};

// Actor 展示映射
const ACTOR_LABELS: Record<string, string> = {
  DEPT: '科室',
  INSURANCE: '医保办',
  FINANCE: '财务',
  SYSTEM: '系统',
};

/**
 * 获取 Webhook 配置
 * 优先从环境变量读取，其次使用默认值
 */
export function getWebhookConfig(): WebhookConfig {
  return {
    webhook_url: process.env.WEBHOOK_URL || '',
    timeout_ms: parseInt(process.env.WEBHOOK_TIMEOUT_MS || '5000', 10),
    max_retries: parseInt(process.env.WEBHOOK_MAX_RETRIES || '3', 10),
  };
}

/**
 * 判断 Webhook 是否已配置
 */
export function isWebhookConfigured(): boolean {
  const config = getWebhookConfig();
  return Boolean(config.webhook_url && config.webhook_url.length > 0);
}

/**
 * 构建 Markdown 格式的更新消息
 */
export function buildMarkdownMessage(notification: CosignNotification): string {
  const stateLabel = STATE_LABELS[notification.current_state] || notification.current_state;
  const prevStateLabel = STATE_LABELS[notification.previous_state] || notification.previous_state;
  const actorLabel = ACTOR_LABELS[notification.actor] || notification.actor;

  const actionDescriptions: Record<string, string> = {
    SUBMIT: '提交会签',
    CONFIRM: '确认会签',
    COSIGN: '会签通过',
    REVIEW: '复核通过',
    REJECT: '拒绝会签',
    SUBMIT_APPEAL: '提交申诉',
    APPROVE_APPEAL: '申诉通过',
  };

  const actionLabel = actionDescriptions[notification.action] || notification.action;

  return `## 📋 会签状态更新

**会签单号**: ${notification.audit_id}
**科室**: ${notification.dept_name}

**状态变更**:
- 上一步: ${prevStateLabel}
- 当前: ${stateLabel}
- 操作人: ${actorLabel}
- 操作: ${actionLabel}

[查看详情](${notification.next_action_link})`;
}

/**
 * 构建文本格式的更新消息
 */
export function buildTextMessage(notification: CosignNotification): string {
  const stateLabel = STATE_LABELS[notification.current_state] || notification.current_state;
  const prevStateLabel = STATE_LABELS[notification.previous_state] || notification.previous_state;

  return `【会签通知】
会签单号: ${notification.audit_id}
科室: ${notification.dept_name}
状态: ${prevStateLabel} → ${stateLabel}
操作人: ${ACTOR_LABELS[notification.actor] || notification.actor}`;
}

/**
 * 构建 Webhook 请求载荷
 */
export function buildWebhookPayload(notification: CosignNotification): WebhookPayload {
  return {
    msgtype: 'markdown',
    markdown: {
      content: buildMarkdownMessage(notification),
    },
  };
}

/**
 * 发送 Webhook 请求（带重试机制）
 */
export async function sendWebhookRequest(
  payload: WebhookPayload,
  config: WebhookConfig
): Promise<{ success: boolean; attempts: number; error?: string }> {
  if (!config.webhook_url) {
    return { success: false, attempts: 0, error: 'Webhook URL not configured' };
  }

  let lastError: string = '';
  const maxRetries = Math.max(0, Math.min(config.max_retries, 5)); // 限制最多5次重试

  for (let attempt = 1; attempt <= maxRetries + 1; attempt++) {
    try {
      const controller = new AbortController();
      const timeoutId = setTimeout(() => controller.abort(), config.timeout_ms);

      const response = await fetch(config.webhook_url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
        signal: controller.signal,
      });

      clearTimeout(timeoutId);

      if (response.ok) {
        return { success: true, attempts: attempt };
      }

      lastError = `HTTP ${response.status}: ${response.statusText}`;
    } catch (err) {
      if (err instanceof Error) {
        if (err.name === 'AbortError') {
          lastError = `Request timeout after ${config.timeout_ms}ms`;
        } else {
          lastError = err.message;
        }
      } else {
        lastError = String(err);
      }
    }

    // 如果不是最后一次尝试，等待后重试
    if (attempt <= maxRetries) {
      // 指数退避: 1s, 2s, 4s...
      await new Promise(resolve => setTimeout(resolve, Math.pow(2, attempt - 1) * 1000));
    }
  }

  return { success: false, attempts: maxRetries + 1, error: lastError };
}

/**
 * 发送会签状态变更通知
 * 这是主要导出函数，供外部调用
 */
export async function notifyCosignTransition(
  notification: CosignNotification
): Promise<{ sent: boolean; attempts: number; error?: string }> {
  // 如果未配置 Webhook，直接返回（不阻塞主流程）
  if (!isWebhookConfigured()) {
    return { sent: false, attempts: 0, error: 'Webhook not configured' };
  }

  const config = getWebhookConfig();
  const payload = buildWebhookPayload(notification);
  const result = await sendWebhookRequest(payload, config);

  return {
    sent: result.success,
    attempts: result.attempts,
    error: result.error,
  };
}

/**
 * 便捷函数：直接从状态转换信息发送通知
 * 调用者只需提供基本信息，详细构建由本函数完成
 */
export async function notifyTransition(
  auditId: string,
  deptName: string,
  previousState: string,
  currentState: string,
  action: string,
  actor: string,
  baseUrl?: string
): Promise<{ sent: boolean; attempts: number; error?: string }> {
  const base = baseUrl || process.env.WEBHOOK_BASE_URL || 'http://127.0.0.1:8080';
  const link = `${base}/cosign.html?audit_id=${encodeURIComponent(auditId)}`;

  return notifyCosignTransition({
    audit_id: auditId,
    dept_name: deptName,
    current_state: currentState,
    previous_state: previousState,
    action,
    actor,
    next_action_link: link,
  });
}
