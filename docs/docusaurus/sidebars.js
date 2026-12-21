// @ts-check

/**
 * Creating a sidebar enables you to:
 - create an ordered group of docs
 - render a sidebar for each doc of that group
 - provide next/previous navigation

 The sidebars can be generated from the filesystem, or explicitly defined here.
 Create as many sidebars as you want.

 @type {import('@docusaurus/plugin-content-docs').SidebarsConfig}
 */
const sidebars = {
	documentationSidebar: [
		{
			type: 'category',
			label: 'Overview',
			link: {
				type: 'doc',
				id: 'documentation/index',
			},
			items: [
				'documentation/quickstart/index',
			],
		},
		{
			type: 'category',
			label: 'Install and Deploy',
			link: {
				type: 'doc',
				id: 'documentation/installation/index',
			},
			items: [
				'documentation/installation/tui',
				'documentation/installation/docker',
				'documentation/installation/kubernetes',
			],
		},
		{
			type: 'category',
			label: 'Use the Platform',
			items: [
				'documentation/guides/platform-usage/explore-platform-interface',
			],
		},
		{
			type: 'category',
			label: 'Publish and Integrate Data',
			items: [
				'documentation/guides/backoffice/join-a-group',
				'documentation/guides/backoffice/publish-a-dataset',
				{
					type: 'category',
					label: 'Configure a web service',
					items: [
						'documentation/guides/backoffice/configure-wfs',
						'documentation/guides/backoffice/configure-wms',
						'documentation/guides/backoffice/configure-wmts',
						'documentation/guides/backoffice/configure-dynamic-http',
					],
				},
				{
					type: 'category',
					label: 'Dataset',
					link: {
						type: 'doc',
						id: 'documentation/guides/backoffice/resource-fields',
					},
					items: [
						'documentation/guides/backoffice/distribution-fields',
					],
				},
				{
					type: 'category',
					label: 'Software',
					items: [
						'documentation/guides/backoffice/software-application-fields',
						'documentation/guides/backoffice/software-source-code-fields',
					],
				},
			],
		},
		{
			type: 'category',
			label: 'Administration',
			items: [
				'documentation/guides/backoffice/set-up-backoffice',
				'documentation/guides/backoffice/roles-and-access',
				'documentation/guides/backoffice/notifications',
			],
		},
		{
			type: 'category',
			label: 'Help',
			items: [
				'documentation/installation/troubleshooting',
				'documentation/guides/backoffice/troubleshooting',
			],
		},
		{
			type: 'category',
			label: 'Reference',
			items: [
				'documentation/system-reference/api',
				'documentation/system-reference/architecture',
				{
					type: 'category',
					label: 'Services',
					link: {
						type: 'doc',
						id: 'documentation/system-reference/services/index',
					},
					items: [
						'documentation/system-reference/services/scientific-metadata',
						{
							type: 'category',
							label: 'Converter',
							link: {
								type: 'doc',
								id: 'documentation/system-reference/services/converter/index',
							},
							items: [
								'documentation/system-reference/services/converter/plugins',
							],
						},
					],
				},
				{
					type: 'category',
					label: 'Data Formats',
					link: {
						type: 'doc',
						id: 'documentation/system-reference/data-formats/index',
					},
					items: [
						'documentation/system-reference/data-formats/dcat-ap',
						'documentation/system-reference/data-formats/geojson',
						{
							type: 'category',
							label: 'CoverageJSON',
							link: {
								type: 'doc',
								id: 'documentation/system-reference/data-formats/coveragejson/index',
							},
							items: [
								'documentation/system-reference/data-formats/coveragejson/error-bars',
								'documentation/system-reference/data-formats/coveragejson/scatter-plot-guide',
							],
						},
					],
				},
				'documentation/system-reference/repositories',
				'documentation/system-reference/glossary',
			],
		},
	],
};

export default sidebars;
