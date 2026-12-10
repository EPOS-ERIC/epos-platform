import { httpUrlValidationMessage } from './http-url';

describe('httpUrlValidationMessage', () => {
  it('returns the same actionable detail used by save validation', () => {
    expect(httpUrlValidationMessage('example.org', 'Quality annotation')).toBe(
      'Quality annotation must be an absolute HTTPS URL with a host.'
    );
    expect(httpUrlValidationMessage('http://example.org', 'Quality annotation')).toBe(
      'Quality annotation must be an absolute HTTPS URL with a host.'
    );
    expect(httpUrlValidationMessage('https://example.org', 'Quality annotation')).toBeNull();
    expect(httpUrlValidationMessage('', 'Downloadable file URL', true)).toBe(
      'Downloadable file URL is required.'
    );
  });
});
