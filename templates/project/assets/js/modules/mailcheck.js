import Mailcheck from 'mailcheck';

const DOMAINS = [
  ...Mailcheck.defaultDomains,
  'proton.me',
  'hey.com',
  'fastmail.com',
];

const SECOND_LEVEL_DOMAINS = [
  ...Mailcheck.defaultSecondLevelDomains,
  'co',
  'ac',
  'or',
  'go',
];

const TOP_LEVEL_DOMAINS = [
  ...Mailcheck.defaultTopLevelDomains,
  'io',
  'ai',
  'dev',
  'app',
  'ke',
  'uk',
  'de',
];

export function suggestEmailCorrection(rawEmail) {
  const email = String(rawEmail || '').trim();
  if (!email || !email.includes('@')) return '';

  let suggestion = '';
  Mailcheck.run({
    email,
    domains: DOMAINS,
    secondLevelDomains: SECOND_LEVEL_DOMAINS,
    topLevelDomains: TOP_LEVEL_DOMAINS,
    suggested: (res) => {
      if (res && res.full && res.full.toLowerCase() !== email.toLowerCase()) {
        suggestion = res.full;
      }
    },
  });

  return suggestion;
}
