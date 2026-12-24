UiToolset.RegisterAlpineState(() => {
  Alpine.data("resourceUsage", () => ({
    // AuxiliaryState
    refreshIntervalSecs: 20,
    resourceUsageRows: [],
    async updateResourceUsage() {
      const currentUsageResource = await fetch(
        `${Infinite.OsApiBasePath}/v1/o11y/overview/`,
        {
          method: "GET",
          headers: {
            Accept: "application/json",
            "Content-Type": "application/json",
          },
        },
      )
        .then((apiResponse) => {
          if (!apiResponse.ok) {
            throw new Error(`BadHttpResponseCode: ${apiResponse.status}`);
          }

          return apiResponse.json();
        })
        .then((jsonResponse) => jsonResponse.body.currentUsage)
        .catch((error) => {
          console.error(`ReadO11yOverviewError: ${error}`);
          return null;
        });

      if (!currentUsageResource) {
        return;
      }

      const newUsageRow = {
        time: Date.now(),
        memUsagePercent: currentUsageResource.memUsagePercent / 100,
        cpuUsagePercent: currentUsageResource.cpuUsagePercent / 100,
        storageUsagePercent: currentUsageResource.storageUsage / 100,
      };
      this.resourceUsageRows = [...this.resourceUsageRows, newUsageRow].slice(
        -15,
      );
    },

    init() {
      void this.updateResourceUsage();
      setInterval(() => {
        void this.updateResourceUsage();
      }, Number.parseInt(this.refreshIntervalSecs, 10) * 1000);
    },
  }));

  Alpine.data("services", () => ({
    // PrimaryState
    service: {},
    resetPrimaryStates() {
      this.service = {
        name: "",
        version: "",
        envs: [],
        portBindings: [],
        startupFile: "",
        autoStart: "",
        timeoutStartSecs: "",
        autoRestart: "",
        maxStartRetries: "",
        autoCreateMapping: "",
        startCmd: "",
        avatarUrl: "",
        execUser: "",
        workingDirectory: "",
        logOutputPath: "",
        logErrorPath: "",
      };
    },
    init() {
      this.resetPrimaryStates();
    },

    // AuxiliaryState
    targetServiceType: "installables",
    selectedInstallableServiceType: "runtime",
    selectedInstallableServiceName: "",
    selectedInstallableServiceAvailableVersions: [],
    updateSelectedInstallableService(installableServiceName) {
      this.selectedInstallableServiceName = installableServiceName;

      const installableService = JSON.parse(
        document.getElementById(
          `installableServiceEntity_${installableServiceName}`,
        ).textContent,
      );

      this.service.name = installableServiceName;
      this.service.version = installableService.versions[0];
      this.service.envs = installableService.envs;
      this.service.portBindings = installableService.portBindings;

      this.selectedInstallableServiceAvailableVersions =
        installableService.versions;
    },
    updateServiceStatus(serviceName, desiredStatus) {
      return htmx
        .ajax("PUT", `${Infinite.OsApiBasePath}/v1/services/`, {
          swap: "none",
          values: { name: serviceName, status: desiredStatus },
        })
        .then(() => window.dispatchEvent(new Event("update:service")));
    },
    resetAuxiliaryStates() {
      this.targetServiceType = "installables";
      this.selectedInstallableServiceType = "runtime";
      this.selectedInstallableServiceName = "";
      this.selectedInstallableServiceAvailableVersions = [];
    },

    // ModalState
    isServiceInstallationModalOpen: false,
    openServiceInstallationModal() {
      this.resetPrimaryStates();
      this.resetAuxiliaryStates();

      this.isServiceInstallationModalOpen = true;
    },
    closeServiceInstallationModal() {
      this.isServiceInstallationModalOpen = false;
    },
    installService() {
      const serviceInstallationAttributes = Object.assign({}, this.service);
      for (const [serviceAttrName, serviceAttrValue] of Object.entries(
        serviceInstallationAttributes,
      )) {
        if (serviceAttrValue === null || serviceAttrValue === undefined) {
          delete serviceInstallationAttributes[serviceAttrName];
          continue;
        }

        if (
          (typeof serviceAttrValue === "string" ||
            Array.isArray(serviceAttrValue)) &&
          serviceAttrValue.length === 0
        ) {
          delete serviceInstallationAttributes[serviceAttrName];
        }
      }

      this.closeServiceInstallationModal();

      UiToolset.JsonAjax(
        "POST",
        `${Infinite.OsApiBasePath}/v1/services/${this.targetServiceType}/`,
        serviceInstallationAttributes,
      )
        .then(() => {
          if (this.targetServiceType === "custom") {
            return window.dispatchEvent(new Event("install:custom-service"));
          }

          this.$store.main.refreshScheduledTasksPopover();
        })
        .catch((error) => {
          throw new Error(`InstallServiceError: ${error.message}`);
        });
    },
    isUpdateInstalledServiceModalOpen: false,
    parseInstalledServiceEnvs(installedServiceEnvs) {
      const serviceEnvs = [];
      for (const serviceEnv of installedServiceEnvs) {
        const serviceEnvParts = serviceEnv.split("=");
        if (serviceEnvParts.length !== 2) {
          continue;
        }

        serviceEnvs.push({
          name: serviceEnvParts[0],
          value: serviceEnvParts[1],
        });
      }
      return serviceEnvs;
    },
    openUpdateInstalledServiceModal(installedServiceName) {
      this.resetPrimaryStates();
      this.resetAuxiliaryStates();

      const installedServiceEntity = JSON.parse(
        document.getElementById(
          `installedServiceEntity_${installedServiceName}`,
        ).textContent,
      );
      // The entity comes from the server-rendered JSON script, not from user
      // input, and the API validates every field on update.
      // nosemgrep: javascript.lang.security.insecure-object-assign.insecure-object-assign
      this.service = Object.assign({}, installedServiceEntity);

      this.service.envs = this.parseInstalledServiceEnvs(
        installedServiceEntity.envs,
      );

      if (this.service.nature !== "custom") {
        if (this.service.nature === "multi") {
          installedServiceName = installedServiceName.split("_")[0];
        }

        const installableServiceEntity = JSON.parse(
          document.getElementById(
            `installableServiceEntity_${installedServiceName}`,
          ).textContent,
        );
        this.selectedInstallableServiceAvailableVersions =
          installableServiceEntity.versions;
      }

      this.isUpdateInstalledServiceModalOpen = true;
    },
    closeUpdateInstalledServiceModal() {
      this.isUpdateInstalledServiceModalOpen = false;
    },
    async updateService() {
      const serviceAttributesToUpdate = Object.assign({}, this.service);
      for (const [serviceAttrName, serviceAttrValue] of Object.entries(
        serviceAttributesToUpdate,
      )) {
        if (serviceAttrName === "status") {
          continue;
        }

        if (serviceAttrValue === null || serviceAttrValue === undefined) {
          delete serviceAttributesToUpdate[serviceAttrName];
          continue;
        }

        if (
          typeof serviceAttrValue === "string" &&
          serviceAttrValue.length === 0
        ) {
          delete serviceAttributesToUpdate[serviceAttrName];
        }
      }

      this.closeUpdateInstalledServiceModal();

      UiToolset.JsonAjax(
        "PUT",
        `${Infinite.OsApiBasePath}/v1/services/`,
        serviceAttributesToUpdate,
      )
        .then(() => window.dispatchEvent(new Event("update:service")))
        .catch((error) =>
          Alpine.store("toast").displayToast(error.message, "danger"),
        );
    },
    isUninstallServiceModalOpen: false,
    openUninstallServiceModal(name) {
      this.resetPrimaryStates();

      this.service.name = name;
      this.isUninstallServiceModalOpen = true;
    },
    closeUninstallServiceModal() {
      this.isUninstallServiceModalOpen = false;
    },
    uninstallService() {
      htmx
        .ajax(
          "DELETE",
          `${Infinite.OsApiBasePath}/v1/services/${this.service.name}/`,
          {
            swap: "none",
          },
        )
        .then(() => window.dispatchEvent(new Event("delete:service")))
        .finally(() => this.closeUninstallServiceModal());
    },
  }));

  Alpine.data("carouselItemTooltip", () => ({
    isTooltipVisible: false,
    tooltipCoordinates: { top: 0, left: 0 },
    viewportChangeHandler: null,

    get resolvedTooltipStyle() {
      return {
        visibility: this.isTooltipVisible ? "visible" : "hidden",
        opacity: this.isTooltipVisible ? "1" : "0",
        top: `${this.tooltipCoordinates.top}px`,
        left: `${this.tooltipCoordinates.left}px`,
      };
    },

    init() {
      this.viewportChangeHandler = () => {
        if (this.isTooltipVisible) {
          this.showTooltip();
        }
      };
      window.addEventListener("scroll", this.viewportChangeHandler, true);
      window.addEventListener("resize", this.viewportChangeHandler);
    },

    destroy() {
      window.removeEventListener("scroll", this.viewportChangeHandler, true);
      window.removeEventListener("resize", this.viewportChangeHandler);
    },

    showTooltip() {
      const viewportPaddingPx = 4;
      const tooltipOffsetPx = 6;
      const triggerRect = this.$el.getBoundingClientRect();
      const tooltipRect = this.$refs.tooltip.getBoundingClientRect();

      let top = triggerRect.bottom + tooltipOffsetPx;
      if (top + tooltipRect.height > window.innerHeight - viewportPaddingPx) {
        top = triggerRect.top - tooltipRect.height - tooltipOffsetPx;
      }
      top = Math.max(top, viewportPaddingPx);

      const centeredLeft =
        triggerRect.left + triggerRect.width / 2 - tooltipRect.width / 2;
      const maximumLeft = Math.max(
        viewportPaddingPx,
        window.innerWidth - tooltipRect.width - viewportPaddingPx,
      );
      const left = Math.min(
        Math.max(centeredLeft, viewportPaddingPx),
        maximumLeft,
      );

      this.tooltipCoordinates = { top, left };
      this.isTooltipVisible = true;
    },

    hideTooltip() {
      this.isTooltipVisible = false;
    },
  }));
});
