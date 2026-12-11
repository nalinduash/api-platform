/*
 * Copyright (c) 2026, WSO2 LLC. (https://www.wso2.com).
 *
 * WSO2 LLC. licenses this file to you under the Apache License,
 * Version 2.0 (the "License"); you may not use this file except
 * in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

import { beforeEach, describe, expect, it, vi } from 'vitest';

const get = vi.fn();
vi.mock('../clients/publicApiClient', () => ({ get: (...args: unknown[]) => get(...args) }));

const createProviderTemplate = vi.fn();
const getProviderTemplates = vi.fn();
vi.mock('./providerTemplateApis', () => ({
  createProviderTemplate: (...args: unknown[]) => createProviderTemplate(...args),
  getProviderTemplates: (...args: unknown[]) => getProviderTemplates(...args),
}));
vi.mock('../paths', () => ({ PLATFORM_API_BASE_URL: '/cp' }));

const config = vi.hoisted(() => ({ url: 'https://hub.test/v1', enabled: true }));
vi.mock('../config.env', () => ({
  get API_BASE_URLS() {
    return { modelHubApi: config.url };
  },
  isFeatureEnabled: () => config.enabled,
}));

import {
  addHubProviderToOrganization,
  findTemplateForHubProvider,
  getModelHubProviders,
  getHubImportErrorMessage,
  toImportBody,
  getModelHubTemplate,
  getHubProvidersToOffer,
  isModelHubEnabled,
  toModelHubProvider,
} from './modelHubApis';
import type { ProviderTemplate } from '../utils/types';

const vllm = {
  name: 'vllm',
  version: '1.0',
  displayName: 'vLLM',
  hosting: 'self-hosted',
  certification: { level: 'validated', since: '2026-11-17T13:13:47Z' },
};
const openai = { ...vllm, name: 'openai', displayName: 'OpenAI', iconUrl: 'providers/openai/versions/1.0/icon' };

beforeEach(() => {
  get.mockReset();
  createProviderTemplate.mockReset();
  getProviderTemplates.mockReset();
  config.url = 'https://hub.test/v1';
  config.enabled = true;
});

describe('isModelHubEnabled', () => {
  it('needs both the flag and a Hub URL', () => {
    expect(isModelHubEnabled()).toBe(true);
    config.url = '';
    expect(isModelHubEnabled()).toBe(false);
    config.url = 'https://hub.test/v1';
    config.enabled = false;
    expect(isModelHubEnabled()).toBe(false);
  });
});

describe('toModelHubProvider', () => {
  it('reads the certification level from the certification block', () => {
    expect(toModelHubProvider(vllm).certificationLevel).toBe('validated');
    expect(toModelHubProvider({ ...vllm, certification: undefined }).certificationLevel).toBe('');
  });

  it('resolves the icon against the Hub URL', () => {
    expect(toModelHubProvider(openai).iconUrl).toBe('https://hub.test/v1/providers/openai/versions/1.0/icon');
  });

  it('drops an icon that is not the Hub icon route', () => {
    for (const iconUrl of ['https://evil.test/x.png', 'javascript:alert(1)', '../secret']) {
      expect(toModelHubProvider({ ...openai, iconUrl }).iconUrl).toBeUndefined();
    }
  });
});

describe('getModelHubProviders', () => {
  it('reads the list and skips entries without a name', async () => {
    get.mockResolvedValue({ count: 2, data: [vllm, { displayName: 'nameless' }] });
    const providers = await getModelHubProviders();
    expect(providers.map((hubProvider) => hubProvider.name)).toEqual(['vllm']);
    expect(get).toHaveBeenCalledWith('/providers', { limit: 100 }, 'https://hub.test/v1');
  });
});

describe('getModelHubTemplate', () => {
  it('returns the Platform API template body for the picked provider', async () => {
    // The Hub serves the template as the document itself
    get.mockResolvedValue({ id: 'vllm', displayName: 'vLLM', version: 'v1.0', managedBy: 'wso2' });
    const template = await getModelHubTemplate('vllm', '1.0');
    expect(template.id).toBe('vllm');
    expect(get).toHaveBeenCalledWith(
      '/providers/vllm/versions/1.0/templates/platform',
      undefined,
      'https://hub.test/v1'
    );
  });

  it('refuses a template for a different provider', async () => {
    get.mockResolvedValue({ id: 'openai', displayName: 'OpenAI', version: 'v1.0' });
    await expect(getModelHubTemplate('vllm', '1.0')).rejects.toThrow('unexpected template');
  });

  it('refuses a template wrapped in an envelope', async () => {
    get.mockResolvedValue({ data: { id: 'vllm', displayName: 'vLLM', version: 'v1.0' } });
    await expect(getModelHubTemplate('vllm', '1.0')).rejects.toThrow('unexpected template');
  });
});

describe('hubProvidersToOffer', () => {
  const hub = [toModelHubProvider(openai), toModelHubProvider(vllm)];
  const template = (fields: Partial<ProviderTemplate>) =>
    ({ id: 'x', displayName: 'X', version: 'v1.0', ...fields }) as ProviderTemplate;

  it('hides a provider the organization has as a built-in', () => {
    const builtIn = template({ id: 'openai', groupId: 'wso2-openai', managedBy: 'wso2' });
    expect(getHubProvidersToOffer(hub, [builtIn]).map((hubProvider) => hubProvider.name)).toEqual(['vllm']);
  });

  it('never takes a template without a recorded source for a Hub provider, whatever its name', () => {
    const custom = template({ id: 'vllm', groupId: 'vllm', managedBy: 'organization' });
    const oldImport = template({ id: 'vllm', groupId: 'vllm', managedBy: 'model-hub' });
    const notBuiltIn = template({ id: 'openai', groupId: 'wso2-openai', managedBy: 'organization' });
    expect(getHubProvidersToOffer(hub, [custom, oldImport, notBuiltIn])).toHaveLength(2);
  });

  it('offers everything to an organization with no templates', () => {
    expect(getHubProvidersToOffer(hub, [])).toHaveLength(2);
  });

  it('matches an imported template by the Hub provider it recorded, not by its name', () => {
    // Named like openai, but imported from the vLLM entry.
    const imported = template({ id: 'openai', modelHub: { provider: 'vllm', version: '1.0' } });
    expect(getHubProvidersToOffer(hub, [imported]).map((hubProvider) => hubProvider.name)).toEqual(['openai']);
  });

  it('reads the recorded provider from metadata too, as a single template read carries it', () => {
    const imported = template({ id: 'my-template', metadata: { modelHub: { provider: 'vllm', version: '1.0' } } });
    expect(getHubProvidersToOffer(hub, [imported]).map((hubProvider) => hubProvider.name)).toEqual(['openai']);
  });
});

describe('importing a Hub provider', () => {
  const provider = toModelHubProvider(vllm);
  const hubTemplate = {
    id: 'vllm',
    displayName: 'vLLM',
    version: 'v1.0',
    managedBy: 'wso2',
    metadata: { auth: { type: 'apiKey', header: 'Authorization', valuePrefix: 'Bearer ' } },
  } as ProviderTemplate;
  // Platform API names the template after its display name, not the body's id.
  // The list carries the recorded source at the top level.
  const created = {
    ...hubTemplate,
    id: 'vllm-v1-0',
    groupId: 'vllm',
    managedBy: 'model-hub',
    modelHub: { provider: 'vllm', version: '1.0' },
  } as ProviderTemplate;
  const httpError = (status: number) => Object.assign(new Error('request failed'), { status });

  it("never sends 'wso2', which Platform API reserves for its built-ins", () => {
    expect(toImportBody(hubTemplate, provider).managedBy).toBe('model-hub');
  });

  it('imports a self-hosted template without an endpoint, keeping its metadata', () => {
    const body = toImportBody(hubTemplate, provider);
    expect(body.metadata?.endpointUrl).toBeUndefined();
    expect(body.metadata?.auth?.header).toBe('Authorization');
  });

  it('records the Hub provider version the template came from', () => {
    expect(toImportBody(hubTemplate, provider).metadata?.modelHub).toEqual({ provider: 'vllm', version: '1.0' });
    // A template with no metadata at all still gets the record.
    expect(toImportBody({ ...hubTemplate, metadata: undefined }, provider).metadata).toEqual({
      modelHub: { provider: 'vllm', version: '1.0' },
    });
  });

  it('creates the template and returns what Platform API stored', async () => {
    createProviderTemplate.mockResolvedValue(created);
    await expect(addHubProviderToOrganization(provider, hubTemplate)).resolves.toBe(created);
    const [body, base] = createProviderTemplate.mock.calls[0];
    expect(base).toBe('/cp');
    expect(body).toMatchObject({ managedBy: 'model-hub', metadata: { modelHub: { provider: 'vllm', version: '1.0' } } });
    expect(body.metadata?.endpointUrl).toBeUndefined();
  });

  it('uses the existing template when the organization already has it (409)', async () => {
    createProviderTemplate.mockRejectedValue(httpError(409));
    getProviderTemplates.mockResolvedValue({ list: [{ id: 'openai', displayName: 'OpenAI', version: 'v1.0' }, created] });
    await expect(addHubProviderToOrganization(provider, hubTemplate)).resolves.toBe(created);
  });

  it('finds the existing import by its recorded provider after a 409', async () => {
    createProviderTemplate.mockRejectedValue(httpError(409));
    const renamed = { id: 'my-local-llm', groupId: 'my-local-llm', displayName: 'My Local LLM', version: 'v1.0', modelHub: { provider: 'vllm', version: '1.0' } } as ProviderTemplate;
    getProviderTemplates.mockResolvedValue({ list: [{ id: 'vllm', displayName: 'vllm', version: 'v1.0', modelHub: { provider: 'other', version: '1.0' } }, renamed] });
    await expect(addHubProviderToOrganization(provider, hubTemplate)).resolves.toBe(renamed);
  });

  it('passes a 409 to the caller when the template of that name is not this Hub provider', async () => {
    createProviderTemplate.mockRejectedValue(httpError(409));
    const custom = { id: 'vllm', groupId: 'vllm', displayName: 'vLLM', version: 'v1.0', managedBy: 'organization' } as ProviderTemplate;
    getProviderTemplates.mockResolvedValue({ list: [custom] });
    await expect(addHubProviderToOrganization(provider, hubTemplate)).rejects.toMatchObject({ status: 409 });
  });

  it('passes a permission failure (403) to the caller', async () => {
    createProviderTemplate.mockRejectedValue(httpError(403));
    await expect(addHubProviderToOrganization(provider, hubTemplate)).rejects.toMatchObject({ status: 403 });
    expect(getProviderTemplates).not.toHaveBeenCalled();
  });

  it('finds the latest version of a built-in for its Hub provider', () => {
    const azure = toModelHubProvider({ ...vllm, name: 'azure-openai', displayName: 'Azure OpenAI' });
    const templates = [
      { id: 'azure-openai', groupId: 'wso2-azure-openai', managedBy: 'wso2', displayName: 'Azure OpenAI', version: 'v1.0', isLatest: false },
      { id: 'azure-openai-v2-0', groupId: 'wso2-azure-openai', managedBy: 'wso2', displayName: 'Azure OpenAI', version: 'v2.0', isLatest: true },
    ] as ProviderTemplate[];
    expect(findTemplateForHubProvider(azure, templates)?.id).toBe('azure-openai-v2-0');
    expect(getHubProvidersToOffer([azure], templates)).toEqual([]);
  });
});

describe('hubImportErrorMessage', () => {
  const apiError = (status: number, code?: string, message = 'request failed') =>
    Object.assign(new Error(message), { status, code });

  it("shows Platform API's reason when it rejects the template", () => {
    // The real reply for a private-network server URL, seen in the end-to-end run.
    const error = apiError(400, 'VALIDATION_FAILED', 'The metadata endpointUrl must be a valid, publicly reachable URL.');
    expect(getHubImportErrorMessage(error)).toBe('The metadata endpointUrl must be a valid, publicly reachable URL.');
  });

  it('explains a permission failure', () => {
    expect(getHubImportErrorMessage(apiError(403, 'FORBIDDEN'))).toBe('You do not have permission to add provider templates.');
  });

  it('explains a name clash with a template that is not from the Hub', () => {
    expect(getHubImportErrorMessage(apiError(409, 'CONFLICT'))).toBe(
      'A provider template with this name already exists. Rename that template, then add this provider again.'
    );
  });

  it('keeps other failures generic', () => {
    expect(getHubImportErrorMessage(apiError(500, 'INTERNAL', 'db at 10.0.0.5 down'))).toBe(
      'The provider could not be added from the Model Hub. Try again.'
    );
    expect(getHubImportErrorMessage(new TypeError('Failed to fetch'))).toBe(
      'The provider could not be added from the Model Hub. Try again.'
    );
  });
});
