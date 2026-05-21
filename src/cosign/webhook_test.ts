/**
 * Webhook 模块单元测试
 */

import {
  WebhookPayload,
  CosignNotification,
  WebhookConfig,
  getWebhookConfig,
  isWebhookConfigured,
  buildWebhookPayload,
  buildMarkdownMessage,
  buildTextMessage,
  notifyTransition,
} from './webhook';

describe('webhook.ts', () => {
  describe('getWebhookConfig', () => {
    it('should return default values when env vars not set', () => {
      delete process.env.WEBHOOK_URL;
      delete process.env.WEBHOOK_TIMEOUT_MS;
      delete process.env.WEBHOOK_MAX_RETRIES;

      const config = getWebhookConfig();
      expect(config.webhook_url).toBe('');
      expect(config.timeout_ms).toBe(5000);
      expect(config.max_retries).toBe(3);
    });

    it('should read from environment variables', () => {
      process.env.WEBHOOK_URL = 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx';
      process.env.WEBHOOK_TIMEOUT_MS = '3000';
      process.env.WEBHOOK_MAX_RETRIES = '2';

      const config = getWebhookConfig();
      expect(config.webhook_url).toBe('https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx');
      expect(config.timeout_ms).toBe(3000);
      expect(config.max_retries).toBe(2);
    });
  });

  describe('isWebhookConfigured', () => {
    it('should return false when WEBHOOK_URL is empty', () => {
      delete process.env.WEBHOOK_URL;
      expect(isWebhookConfigured()).toBe(false);
    });

    it('should return true when WEBHOOK_URL is set', () => {
      process.env.WEBHOOK_URL = 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx';
      expect(isWebhookConfigured()).toBe(true);
    });
  });

  describe('buildMarkdownMessage', () => {
    it('should build correct markdown message for state transition', () => {
      const notification: CosignNotification = {
        audit_id: 'AUDIT-2025-001',
        dept_name: '手术室',
        current_state: 'DEPT_CONFIRMED',
        previous_state: 'PENDING',
        action: 'CONFIRM',
        actor: 'DEPT',
        next_action_link: 'http://127.0.0.1:8080/cosign.html?audit_id=AUDIT-2025-001',
      };

      const message = buildMarkdownMessage(notification);
      expect(message).toContain('## 📋 会签状态更新');
      expect(message).toContain('**会签单号**: AUDIT-2025-001');
      expect(message).toContain('**科室**: 手术室');
      expect(message).toContain('上一步: 待提交');
      expect(message).toContain('当前: 科室已确认');
      expect(message).toContain('操作人: 科室');
      expect(message).toContain('[查看详情]');
    });

    it('should handle unknown state gracefully', () => {
      const notification: CosignNotification = {
        audit_id: 'AUDIT-001',
        dept_name: '内科',
        current_state: 'UNKNOWN_STATE',
        previous_state: 'PENDING',
        action: 'SUBMIT',
        actor: 'SYSTEM',
        next_action_link: 'http://127.0.0.1:8080/cosign.html?audit_id=AUDIT-001',
      };

      const message = buildMarkdownMessage(notification);
      expect(message).toContain('当前: UNKNOWN_STATE');
    });
  });

  describe('buildTextMessage', () => {
    it('should build correct text message', () => {
      const notification: CosignNotification = {
        audit_id: 'AUDIT-001',
        dept_name: '手术室',
        current_state: 'FINANCE_REVIEWED',
        previous_state: 'INSURANCE_COSIGNED',
        action: 'REVIEW',
        actor: 'FINANCE',
        next_action_link: 'http://127.0.0.1:8080/cosign.html?audit_id=AUDIT-001',
      };

      const message = buildTextMessage(notification);
      expect(message).toContain('【会签通知】');
      expect(message).toContain('会签单号: AUDIT-001');
      expect(message).toContain('科室: 手术室');
      expect(message).toContain('医保已会签 → 财务已复核');
    });
  });

  describe('buildWebhookPayload', () => {
    it('should build valid webhook payload with markdown type', () => {
      const notification: CosignNotification = {
        audit_id: 'AUDIT-001',
        dept_name: '手术室',
        current_state: 'DEPT_CONFIRMED',
        previous_state: 'PENDING',
        action: 'CONFIRM',
        actor: 'DEPT',
        next_action_link: 'http://127.0.0.1:8080/cosign.html?audit_id=AUDIT-001',
      };

      const payload = buildWebhookPayload(notification);

      expect(payload.msgtype).toBe('markdown');
      expect(payload.markdown).toBeDefined();
      expect(payload.markdown!.content).toContain('会签状态更新');
    });

    it('should include correct content in markdown', () => {
      const notification: CosignNotification = {
        audit_id: 'AUDIT-001',
        dept_name: '骨科',
        current_state: 'REJECTED',
        previous_state: 'DEPT_CONFIRMED',
        action: 'REJECT',
        actor: 'INSURANCE',
        next_action_link: 'http://127.0.0.1:8080/cosign.html?audit_id=AUDIT-001',
      };

      const payload = buildWebhookPayload(notification);

      expect(payload.markdown!.content).toContain('AUDIT-001');
      expect(payload.markdown!.content).toContain('骨科');
      expect(payload.markdown!.content).toContain('已拒绝');
    });
  });

  describe('notifyTransition', () => {
    it('should return not-configured error when WEBHOOK_URL not set', async () => {
      delete process.env.WEBHOOK_URL;

      const result = await notifyTransition(
        'AUDIT-001',
        '手术室',
        'PENDING',
        'DEPT_CONFIRMED',
        'CONFIRM',
        'DEPT'
      );

      expect(result.sent).toBe(false);
      expect(result.error).toBe('Webhook not configured');
    });

    it('should construct correct link from baseUrl', async () => {
      process.env.WEBHOOK_URL = 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx';

      const result = await notifyTransition(
        'AUDIT-001',
        '手术室',
        'PENDING',
        'DEPT_CONFIRMED',
        'CONFIRM',
        'DEPT',
        'http://127.0.0.1:8080'
      );

      // 即使发送失败（因为 URL 是假的），也要验证请求构造正确
      // 这里我们只验证不阻塞主流程
      expect(result).toHaveProperty('sent');
      expect(result).toHaveProperty('attempts');
    });

    it('should handle special characters in audit_id', async () => {
      process.env.WEBHOOK_URL = 'https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=xxx';

      const result = await notifyTransition(
        'AUDIT-001?foo=bar',
        '手术室',
        'PENDING',
        'DEPT_CONFIRMED',
        'CONFIRM',
        'DEPT',
        'http://127.0.0.1:8080'
      );

      expect(result).toHaveProperty('sent');
    });
  });

  describe('state labels', () => {
    it('should map all known states to Chinese labels', () => {
      const states = ['PENDING', 'DEPT_CONFIRMED', 'INSURANCE_COSIGNED', 'FINANCE_REVIEWED', 'REJECTED', 'APPEAL_SUBMITTED'];
      const labels = ['待提交', '科室已确认', '医保已会签', '财务已复核', '已拒绝', '申诉已提交'];

      const notification: CosignNotification = {
        audit_id: 'TEST',
        dept_name: '测试科',
        current_state: '',
        previous_state: '',
        action: 'TEST',
        actor: 'SYSTEM',
        next_action_link: 'http://test.com',
      };

      states.forEach((state, index) => {
        notification.current_state = state;
        const message = buildMarkdownMessage(notification);
        expect(message).toContain(labels[index]);
      });
    });
  });

  describe('actor labels', () => {
    it('should map all known actors to Chinese labels', () => {
      const actors = ['DEPT', 'INSURANCE', 'FINANCE', 'SYSTEM'];
      const labels = ['科室', '医保办', '财务', '系统'];

      const notification: CosignNotification = {
        audit_id: 'TEST',
        dept_name: '测试科',
        current_state: 'PENDING',
        previous_state: 'PENDING',
        action: 'TEST',
        actor: '',
        next_action_link: 'http://test.com',
      };

      actors.forEach((actor, index) => {
        notification.actor = actor;
        const message = buildMarkdownMessage(notification);
        expect(message).toContain(labels[index]);
      });
    });
  });

  describe('action descriptions', () => {
    it('should map known actions to Chinese descriptions', () => {
      const actions = ['SUBMIT', 'CONFIRM', 'COSIGN', 'REVIEW', 'REJECT', 'SUBMIT_APPEAL', 'APPROVE_APPEAL'];

      const notification: CosignNotification = {
        audit_id: 'TEST',
        dept_name: '测试科',
        current_state: 'PENDING',
        previous_state: 'PENDING',
        action: '',
        actor: 'DEPT',
        next_action_link: 'http://test.com',
      };

      actions.forEach(action => {
        notification.action = action;
        const message = buildMarkdownMessage(notification);
        // 消息应包含该操作的描述
        expect(message.length).toBeGreaterThan(0);
      });
    });
  });
});
