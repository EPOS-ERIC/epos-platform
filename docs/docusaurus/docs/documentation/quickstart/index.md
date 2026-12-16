---
title: Quickstart
---

import Tabs from '@theme/Tabs';
import TabItem from '@theme/TabItem';

This guide will get you up and running with a local instance of the EPOS Platform. You'll deploy the services, then add catalogue records through the Backoffice.

## Prerequisites

Before you begin, make sure you have the following installed and running:

- **Docker:** The EPOS Platform runs in containers, so you'll need Docker. [Learn how to install Docker](https://docs.docker.com/get-started/get-docker/).
- **System Requirements:** At least 4GB of RAM, 2 CPU cores, and 10GB of free storage.
- **A command-line terminal:** The installation is done via the command line.

---

## 1. Install the EPOS CLI

First, install the `epos-cli` command-line interface (CLI). The installer adds the `epos-cli` command to your shell. Choose the tab for your operating system below.

<Tabs>
  <TabItem value="linux-macos" label="Linux / macOS">
        You can install the CLI with a single command in your terminal:
        ```bash
        curl -fsSL https://raw.githubusercontent.com/EPOS-ERIC/epos-platform/main/cli/install.sh | bash
        ```
  </TabItem>
  <TabItem value="windows" label="Windows">
    <p>For Windows, you'll download the command-line tool directly:</p>
    <ol>
      <li>Go to the <a href="https://github.com/EPOS-ERIC/epos-platform/releases">EPOS CLI releases page</a>.</li>
      <li>Download the latest file named <code>epos-cli-windows-amd64.exe</code>.</li>
      <li>Rename the downloaded file to <code>epos-cli.exe</code>.</li>
      <li>Move this file to a memorable location, for example, <code>C:\epos</code>.</li>
    </ol>
    <p>To use the CLI, open a terminal (like Command Prompt or PowerShell) and navigate to the folder where you saved <code>epos-cli.exe</code>. For example:</p>
        ```
cd C:\epos
        ```
    <p>All subsequent <code>epos-cli</code> commands in this guide should be run from that terminal session.</p>
  </TabItem>
</Tabs>

To make sure it's installed correctly, open a new terminal and run:

```bash
epos-cli --version
```

You should see the installed CLI version (the exact version number may vary).

For other installation methods and deployment options, see [Install and Deploy](../installation/index.md).

### Updating the CLI

To keep your CLI up to date, you can use the `update` command. It is the recommended way to get the latest version.

```bash
epos-cli update
```

:::warning

When upgrading across major versions (for example, from `v1.x` to `v2.x`), read the release notes carefully. `v2.0.0` introduces breaking changes in local state handling.

:::

## 2. Deploy the Platform

Now, with Docker running, you can deploy the entire EPOS Platform with a single command. Choose a name for your platform instance (e.g., `my-epos-platform`).

<Tabs defaultValue="tui">
  <TabItem value="tui" label="Interactive TUI (Recommended)">

Launch the interactive TUI:

```bash
epos-cli
```

![TUI Home](/img/tui-home.png)

Click on the `Create New Environment` in the `Docker Environments` section.

![Deploy New Environment](/img/tui-deploy.png)

Enter your environment name (e.g., `my-epos-platform`) and confirm to start the deployment.

The TUI will show progress as Docker images are downloaded and services start.

![TUI Deploy Progress](/img/tui-deploy-progress.png)

  </TabItem>
  <TabItem value="cli" label="Command Line">

Deploy using the CLI command:

```bash
epos-cli docker deploy my-epos-platform
```

![Deploy with CLI](/img/docker-deploy-urls.png)

This command will download all the necessary Docker images and start the services. It might take a few minutes depending on your internet connection.

When it's done, you'll see a confirmation message with the access URLs for your new platform.

  </TabItem>
</Tabs>

## 3. Add catalogue data in the Backoffice

Add catalogue records directly in the Backoffice UI. If Backoffice is not enabled on your deployment, follow [Set up the Backoffice](../guides/backoffice/set-up-backoffice.md) first. You will need access to a group to create records.

You also need a Backoffice account with the global `ADMIN` role to set up the first group. Ask the deployment operator to provision this access before continuing. The local OSS AAI service can seed an initial login account, but the repository does not assign that account the global `ADMIN` role or document a universal bootstrap procedure.

Follow the [dataset publishing walkthrough](../guides/backoffice/publish-a-dataset.md) to create a dataset and connect its distribution to your data service. To add other resource types, see the relevant [Backoffice guides](../guides/backoffice-user-guide.md).

## 4. Explore Your New Platform

Your EPOS Platform is live. After a reviewer publishes your catalogue record, open the Platform GUI to explore it.

Open your web browser and go to the **EPOS Platform GUI** URL shown after deployment (or click `Open` in the TUI). The default URL is [http://localhost:32000/](http://localhost:32000/), but use the printed URL if your machine required different ports.

The Platform GUI lets you browse and search published catalogue records and access their distributions.

Open the [API reference](../system-reference/api.md) using the API URL printed by the CLI. For a local Docker deployment, the default address is `http://localhost:32000/scalar/`.

## Next steps

- **Explore the catalogue:** follow [How to explore the Platform](../guides/platform-usage/explore-platform-interface.md).
- **Contribute to an existing deployment:** [request access to a group](../guides/backoffice/join-a-group.md), then [publish a dataset](../guides/backoffice/publish-a-dataset.md).
- **Set up Backoffice on your deployment:** follow [Backoffice setup](../guides/backoffice/set-up-backoffice.md). This requires deployment administrator access.
- **Customize or operate your deployment:** see [Install and Deploy](../installation/index.md).
