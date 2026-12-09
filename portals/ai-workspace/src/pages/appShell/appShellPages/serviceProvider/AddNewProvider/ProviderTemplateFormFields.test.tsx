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

import { describe, expect, it, vi } from 'vitest';

import { renderWithProviders, screen } from '../../../../../test/utils';
import type { ProviderTemplate } from '../../../../../utils/types';
import ProviderTemplateFormFields from './ProviderTemplateFormFields';
import type { FormState } from './serviceProviderTypes';

const formState = (upstreamUrl: string): FormState => ({
  name: 'My provider',
  description: '',
  version: 'v1.0',
  context: '/my-provider',
  providerType: '',
  upstreamUrl,
  upstreamAuthType: 'api-key',
  upstreamAuthHeader: 'Authorization',
  upstreamAuthValue: '',
  valuePrefix: '',
});

function renderFields(template: ProviderTemplate, upstreamUrl: string) {
  return renderWithProviders(
    <ProviderTemplateFormFields
      formState={formState(upstreamUrl)}
      setFormState={vi.fn()}
      showCredential={false}
      setShowCredential={vi.fn()}
      template={template}
      isLoading={false}
      error={null}
    />
  );
}

const urlField = (): HTMLInputElement =>
  screen.getByPlaceholderText('https://api.openai.com/v1') as HTMLInputElement;

describe('ProviderTemplateFormFields upstream URL', () => {
  it('shows the template URL, disabled, when the template has one', () => {
    renderFields(
      { id: 'openai', displayName: 'OpenAI', version: 'v1.0', metadata: { endpointUrl: 'https://api.openai.com/v1' } } as ProviderTemplate,
      'https://api.openai.com/v1'
    );
    expect(urlField()).toBeDisabled();
    expect(urlField().value).toBe('https://api.openai.com/v1');
  });

  it('asks for the URL when the template has none, as a self-hosted server does', () => {
    renderFields({ id: 'vllm', displayName: 'vLLM', version: 'v1.0', metadata: {} } as ProviderTemplate, '');
    expect(urlField()).toBeEnabled();
    expect(urlField().value).toBe('');
  });
});
