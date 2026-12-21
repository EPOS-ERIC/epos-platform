import { environmentBase } from './environmentBase';

const openSourceVersion = (environmentBase.gitTag === 'GIT_TAG' ? 'dev' : environmentBase.gitTag);
const authRootUrl = decodeURIComponent('__AUTH_ROOT_URL__');

export const environment = {
  ...environmentBase,
  ...{
    production: true,
    eposSiteApiRestUrl: '',
    eposSiteApiRestKey: '',
    esriApiKey: '',
    shareSalt: 'fxUoIlLqLVuN',
    authRootUrl: authRootUrl.startsWith('http') ? authRootUrl : 'http://localhost:35000',
    matomoTrackEvent: false,
    showWelcomePopup: false,
    showGuidedTourNotificationOnStart: false,
    showScientificExamples: true,
    showFairAssessment: false,
    poweredByText: 'This Platform is Powered By EPOS Open Source',
    platformLogoPath: 'assets/img/logo/logo-opensource-1-light.png',
    version: openSourceVersion,
    modules: {
      data: true,
      analysis: false,
      registry: true,
      software: true
    },
  },
};
