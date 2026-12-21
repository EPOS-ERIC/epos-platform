/**
 * This is the base environment configuration containing default values and all environments
 * should inherit from it.
 *
 * Values that are marked as "populated during pipeline" have their values overwritten during
 * the pipeline build stage.
 */
export const environmentBase = {
  production: false,
  version: (require('../../package.json') as Record<string, unknown>).version,
  githash: 'GITHASH', // populated during pipeline
  gitTag: 'GIT_TAG', // populate during pipeline
  commitDate: 'COMMIT_DATE', // populated during pipeline
  eposSiteApiRestUrl: 'EPOS_SITE_API_REST_URL', // populated during pipeline
  eposSiteApiRestKey: 'EPOS_SITE_API_REST_KEY', // populated during pipeline
  esriApiKey: 'EPOS_ESRI_API_KEY', // populated during pipeline
  shareSalt: 'EPOS_SHARE_SALT', // populated during pipeline
  authRootUrl: 'https://aaai.epos-eu.org',
  matomoEndpoint: '', // populated during pipeline on env files
  matomoSiteId: '', // populated during pipeline on env files
  matomoTokenAuth: '', // populated during pipeline
  matomoTrackEvent: true,
  showWelcomePopup: true,
  showGuidedTourNotificationOnStart: true,
  showScientificExamples: true,
  poweredByText: 'This Platform is Powered By EPOS ERIC',
  platformLogoPath: 'assets/img/logo/logo-white.svg',
  menuShare: true,
  minWidth: 900,
  homepage: 'https://www.epos-eu.org',
  aboutpage: 'https://www.epos-eu.org/dataportal',
  termsAndConditions: 'https://www.epos-eu.org/sites/default/files/2026-02/Terms_and_ConditionsJan26_1.pdf',
  vocabularyEndpoint: 'https://registry.epos-eu.org/ncl/system/query',
  fairAssessmentUrl: 'https://ics-c.epos-ip.org/epos-fair-assessment/',
  showFairAssessment: true,
  videos: [
    {
      title: 'Introduction to EPOS',
      url: 'https://www.youtube-nocookie.com/embed/A5-WiWeG5-4'
    },
    {
      title: 'Data search',
      url: 'https://www.youtube-nocookie.com/embed/qpQuBlZBT7Y'
    },
    {
      title: 'Configuration and visualization of services',
      url: 'https://www.youtube-nocookie.com/embed/L2G7ir0cvxI'
    }
  ],
  modules: {
    data: true, // turns the data section on and off
    analysis: false, // turns the analysis section on and off
    registry: true, // turns the analysis section on and off
    software: true // turns the software section on and off
  },
};
