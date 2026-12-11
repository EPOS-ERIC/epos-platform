import { httpUrlValidationMessage, urlComparisonKey } from './http-url';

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

describe('urlComparisonKey', () => {
  it('normalizes the URL scheme and host without lowercasing path or query', () => {
    expect(urlComparisonKey(' HTTPS://EXAMPLE.ORG/Source?Value=A ')).toBe(
      'https://example.org/Source?Value=A'
    );
    expect(urlComparisonKey('https://example.org/source?Value=A')).not.toBe(
      urlComparisonKey('https://example.org/Source?Value=A')
    );
    expect(urlComparisonKey('https://example.org/Source?value=A')).not.toBe(
      urlComparisonKey('https://example.org/Source?Value=A')
    );
  });
});
