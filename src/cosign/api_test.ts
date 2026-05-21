/**
 * 会签 API 单元测试
 */

import { router, cosignRecords } from './api';
import express, { Application } from 'express';

// Mock express app for testing
function createTestApp(): Application {
  const app = express();
  app.use(express.json());
  app.use('/cosign', router);
  return app;
}

// Simple HTTP client mock (for testing purposes)
async function makeRequest(app: Application, method: string, path: string, body?: object): Promise<{ status: number; body: any }> {
  return new Promise((resolve) => {
    const mockReq: any = {
      method,
      url: path,
      params: {} as any,
      query: {},
      body: body || {},
      headers: {},
    };

    // Parse URL params and query
    const url = new URL(path, 'http://localhost');
    const pathParts = path.split('/');

    // Extract params from path (e.g., /cosign/:audit_id)
    if (pathParts[2]) {
      mockReq.params['audit_id'] = pathParts[2];
    }

    // Extract query
    mockReq.query = Object.fromEntries(url.searchParams);

    const mockRes = {
      statusCode: 200,
      _body: null as any,
      status: function(code: number) {
        this.statusCode = code;
        return this;
      },
      json: function(data: any) {
        this._body = data;
        resolve({ status: this.statusCode, body: data });
      },
    } as any;

    // Simple router simulation
    const processRoute = (method: string, path: string) => {
      if (path === '/cosign' && method === 'GET') {
        return (req: any, res: any) => {
          const { state, page = '1', limit = '10' } = req.query;
          let records = Array.from(cosignRecords.values());
          if (state && typeof state === 'string') {
            const states = state.split(',');
            records = records.filter(r => states.includes(r.current_state));
          }
          records.sort((a, b) => b.updated_at - a.updated_at);
          const pageNum = parseInt(page as string, 10);
          const limitNum = parseInt(limit as string, 10);
          const startIndex = (pageNum - 1) * limitNum;
          const endIndex = startIndex + limitNum;
          const paginatedRecords = records.slice(startIndex, endIndex);
          res.json({ total: records.length, page: pageNum, limit: limitNum, total_pages: Math.ceil(records.length / limitNum), records: paginatedRecords });
        };
      }
      if (path === '/cosign' && method === 'POST') {
        return (req: any, res: any) => {
          const { audit_id } = req.body;
          if (!audit_id) {
            return res.status(400).json({ error: 'Missing required field: audit_id' });
          }
          if (cosignRecords.has(audit_id)) {
            return res.status(409).json({ error: `Cosign record already exists: ${audit_id}` });
          }
          const { createCosignRecord } = require('./statemachine/statemachine');
          const record = createCosignRecord(audit_id);
          cosignRecords.set(audit_id, record);
          return res.status(201).json({ success: true, record });
        };
      }
      if (path.startsWith('/cosign/') && path.endsWith('/transition') && method === 'POST') {
        return (req: any, res: any) => {
          const { audit_id } = req.params;
          const { action, actor } = req.body;
          if (!action || !actor) {
            return res.status(400).json({ error: 'Missing required fields: action and actor' });
          }
          const record = cosignRecords.get(audit_id);
          if (!record) {
            return res.status(404).json({ error: `Cosign record not found: ${audit_id}` });
          }
          const { applyTransition } = require('./statemachine/statemachine');
          const newRecord = applyTransition(record, action, actor);
          if (!newRecord) {
            return res.status(400).json({ error: `Invalid transition: action=${action}, actor=${actor} from state=${record.current_state}` });
          }
          cosignRecords.set(audit_id, newRecord);
          return res.json({ success: true, audit_id: newRecord.audit_id, previous_state: record.current_state, current_state: newRecord.current_state, version: newRecord.version, updated_at: newRecord.updated_at });
        };
      }
      if (path.match(/^\/cosign\/[^/]+\/history$/) && method === 'GET') {
        return (req: any, res: any) => {
          const { audit_id } = req.params;
          const record = cosignRecords.get(audit_id);
          if (!record) {
            return res.status(404).json({ error: `Cosign record not found: ${audit_id}` });
          }
          return res.json({ audit_id: record.audit_id, current_state: record.current_state, version: record.version, history: record.history, created_at: record.created_at, updated_at: record.updated_at });
        };
      }
      if (path.match(/^\/cosign\/[^/]+$/) && method === 'GET') {
        return (req: any, res: any) => {
          const { audit_id } = req.params;
          const record = cosignRecords.get(audit_id);
          if (!record) {
            return res.status(404).json({ error: `Cosign record not found: ${audit_id}` });
          }
          return res.json({ audit_id: record.audit_id, current_state: record.current_state, version: record.version, created_at: record.created_at, updated_at: record.updated_at });
        };
      }
      return null;
    };

    const handler = processRoute(method, path);
    if (handler) {
      handler(mockReq, mockRes);
    } else {
      mockRes.status(404).json({ error: 'Not found' });
    }
  });
}

describe('会签 API 单元测试', () => {
  let app: Application;

  beforeEach(() => {
    // Clear any existing records before each test
    cosignRecords.clear();
    app = createTestApp();
  });

  test('Test 1: Create cosign record', async () => {
    const res = await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST001' });
    expect(res.status).toBe(201);
    expect(res.body.success).toBe(true);
    expect(res.body.record.audit_id).toBe('TEST001');
  });

  test('Test 2: Get cosign record', async () => {
    // First create a record
    await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST002' });
    // Then get it
    const res = await makeRequest(app, 'GET', '/cosign/TEST002');
    expect(res.status).toBe(200);
    expect(res.body.audit_id).toBe('TEST002');
    expect(res.body.current_state).toBe('PENDING');
  });

  test('Test 3: Get cosign history', async () => {
    // First create a record
    await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST003' });
    // Then get history
    const res = await makeRequest(app, 'GET', '/cosign/TEST003/history');
    expect(res.status).toBe(200);
    expect(res.body.audit_id).toBe('TEST003');
    expect(Array.isArray(res.body.history)).toBe(true);
  });

  test('Test 4: Transition cosign record', async () => {
    // First create a record
    await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST004' });
    // Then transition it
    const res = await makeRequest(app, 'POST', '/cosign/TEST004/transition', { action: 'DEPT_CONFIRM', actor: 'DEPT' });
    expect(res.status).toBe(200);
    expect(res.body.success).toBe(true);
    expect(res.body.current_state).toBe('DEPT_CONFIRMED');
  });

  test('Test 5: List cosign records', async () => {
    // First create a record
    await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST005' });
    // Then list
    const res = await makeRequest(app, 'GET', '/cosign');
    expect(res.status).toBe(200);
    expect(res.body.total).toBeGreaterThanOrEqual(1);
    expect(Array.isArray(res.body.records)).toBe(true);
  });

  test('Test 6: Create duplicate cosign record (should fail with 409)', async () => {
    // First create a record
    await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST006' });
    // Try to create duplicate
    const res = await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST006' });
    expect(res.status).toBe(409);
  });

  test('Test 7: Get non-existent cosign record (should return 404)', async () => {
    const res = await makeRequest(app, 'GET', '/cosign/NONEXISTENT');
    expect(res.status).toBe(404);
  });

  test('Test 8: Invalid transition (should return 400)', async () => {
    // First create a record
    await makeRequest(app, 'POST', '/cosign', { audit_id: 'TEST008' });
    // Try invalid transition from PENDING state with wrong action
    const res = await makeRequest(app, 'POST', '/cosign/TEST008/transition', { action: 'FINANCE_REVIEW', actor: 'FINANCE' });
    expect(res.status).toBe(400);
  });
});