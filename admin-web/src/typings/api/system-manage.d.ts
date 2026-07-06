declare namespace Api {
  /**
   * namespace SystemManage
   *
   * backend api module: "systemManage"
   */
  namespace SystemManage {
    type CommonSearchParams = Pick<Common.PaginatingCommonParams, 'current' | 'size'>;

    /** role */
    type Role = Common.CommonRecord<{
      /** role name */
      roleName: string;
      /** role code */
      roleCode: string;
      /** role description */
      roleDesc: string;
    }>;

    /** role search params */
    type RoleSearchParams = CommonType.RecordNullable<
      Pick<Api.SystemManage.Role, 'roleName' | 'roleCode' | 'status'> & CommonSearchParams
    >;

    /** role list */
    type RoleList = Common.PaginatingQueryRecord<Role>;

    type RoleOperateParams = Pick<Role, 'roleName' | 'roleCode' | 'roleDesc' | 'status'> & Partial<Pick<Role, 'id'>>;

    /** all role */
    type AllRole = Pick<Role, 'id' | 'roleName' | 'roleCode'>;

    /**
     * user gender
     *
     * - "1": "male"
     * - "2": "female"
     */
    type UserGender = '1' | '2';

    /** user */
    type User = Common.CommonRecord<{
      /** user name */
      userName: string;
      /** user gender */
      userGender: UserGender | null;
      /** user nick name */
      nickName: string;
      /** user phone */
      userPhone: string;
      /** user email */
      userEmail: string;
      /** user role code collection */
      userRoles: string[];
    }>;

    /** user search params */
    type UserSearchParams = CommonType.RecordNullable<
      Pick<Api.SystemManage.User, 'userName' | 'userGender' | 'nickName' | 'userPhone' | 'userEmail' | 'status'> &
        CommonSearchParams
    >;

    /** user list */
    type UserList = Common.PaginatingQueryRecord<User>;

    type UserOperateParams = Pick<
      User,
      'userName' | 'userGender' | 'nickName' | 'userPhone' | 'userEmail' | 'userRoles' | 'status'
    > &
      Partial<Pick<User, 'id'>> & {
        password?: string;
      };

    type AppUser = {
      id: number;
      openid: string;
      unionid: string;
      phone: string;
      nickname: string;
      avatar: string;
      gender: string;
      status: Api.Common.EnableStatus;
      lastLoginAt: string | null;
      createdAt: string;
      updatedAt: string;
    };

    type AppUserSearchParams = CommonType.RecordNullable<
      Pick<AppUser, 'id' | 'openid' | 'phone' | 'nickname' | 'status'> & CommonSearchParams
    >;

    type AppUserList = Common.PaginatingQueryRecord<AppUser>;

    type UserPointsAccount = {
      balance: number;
      frozen: number;
    };

    type UserPointsLedger = {
      id: number;
      userId: number;
      bizType: string;
      bizId: string;
      changeAmount: number;
      balanceAfter: number;
      remark: string;
      createdAt: string;
    };

    type PointsLedgerSearchParams = CommonType.RecordNullable<
      Pick<UserPointsLedger, 'userId' | 'bizType' | 'bizId'> &
        CommonSearchParams & {
          direction: 'credit' | 'debit' | null;
          keyword: string | null;
          startAt: string | null;
          endAt: string | null;
        }
    >;

    type PointsLedgerList = Common.PaginatingQueryRecord<UserPointsLedger>;

    type PointsBalanceDriftItem = {
      userId: number;
      accountBalance: number;
      latestLedgerId: number;
      latestLedgerBalanceAfter: number;
      delta: number;
      latestLedgerAt: string;
      suggestion: string;
    };

    type PointsBalanceReconcileResult = {
      userId: number;
      beforeBalance: number;
      afterBalance: number;
      delta: number;
      ledger: UserPointsLedger;
    };

    type PointsLedgerAnomalySummary = {
      negativeAccounts: number;
      frozenAccounts: number;
      ledgerBalanceDrift: number;
      largeChanges: number;
      largeChangeThreshold: number;
      recentLargeLedgers: UserPointsLedger[];
      recentBalanceDrifts: PointsBalanceDriftItem[];
    };

    type AppUserStats = {
      assets: number;
      favorites: number;
      tasks: number;
      succeededTasks: number;
      failedTasks: number;
      orders: number;
      paidOrders: number;
      revenueCents: number;
    };

    type AppUserDetail = {
      user: AppUser;
      points: UserPointsAccount;
      membership: Membership | null;
      stats: AppUserStats;
      recentLedgers: UserPointsLedger[];
      recentOrders: VIPOrder[];
      recentTasks: AITask[];
      recentAssets: Asset[];
      generatedAt: string;
    };

    type AppUserPointsAdjustDirection = 'credit' | 'debit';

    type AppUserPointsAdjustParams = {
      direction: AppUserPointsAdjustDirection;
      amount: number;
      remark: string;
    };

    /**
     * menu type
     *
     * - "1": directory
     * - "2": menu
     */
    type MenuType = '1' | '2';

    type MenuButton = {
      id?: number;
      menuId?: number;
      /**
       * button code
       *
       * it can be used to control the button permission
       */
      code: string;
      /** button description */
      desc: string;
    };

    type RoleButton = {
      roleId: number;
      menuId: number;
      buttonCode: string;
    };

    /**
     * icon type
     *
     * - "1": iconify icon
     * - "2": local icon
     */
    type IconType = '1' | '2';

    type MenuPropsOfRoute = Pick<
      import('vue-router').RouteMeta,
      | 'i18nKey'
      | 'keepAlive'
      | 'constant'
      | 'order'
      | 'href'
      | 'hideInMenu'
      | 'activeMenu'
      | 'multiTab'
      | 'fixedIndexInTab'
      | 'query'
    >;

    type Menu = Common.CommonRecord<{
      /** parent menu id */
      parentId: number;
      /** menu type */
      menuType: MenuType;
      /** menu name */
      menuName: string;
      /** route name */
      routeName: string;
      /** route path */
      routePath: string;
      /** component */
      component?: string;
      /** iconify icon name or local icon name */
      icon: string;
      /** icon type */
      iconType: IconType;
      /** buttons */
      buttons?: MenuButton[] | null;
      /** children menu */
      children?: Menu[] | null;
    }> &
      MenuPropsOfRoute;

    /** menu list */
    type MenuList = Common.PaginatingQueryRecord<Menu>;

    type MenuOperateParams = Pick<
      Menu,
      | 'parentId'
      | 'menuType'
      | 'menuName'
      | 'routeName'
      | 'routePath'
      | 'component'
      | 'icon'
      | 'iconType'
      | 'i18nKey'
      | 'keepAlive'
      | 'constant'
      | 'order'
      | 'href'
      | 'hideInMenu'
      | 'activeMenu'
      | 'multiTab'
      | 'fixedIndexInTab'
      | 'status'
      | 'buttons'
    > &
      Partial<Pick<Menu, 'id'>>;

    type MenuTree = {
      id: number;
      label: string;
      pId: number;
      children?: MenuTree[];
    };

    type RoleMenuOperateParams = {
      roleId: number;
      menuIds: number[];
    };

    type RoleButtonOperateParams = {
      roleId: number;
      buttons: Pick<RoleButton, 'menuId' | 'buttonCode'>[];
    };

    type ToolCategory = {
      id: number;
      name: string;
      code: string;
      sort: number;
      enabled: boolean;
      createdAt: string;
      updatedAt: string;
    };

    type ToolCategorySearchParams = CommonType.RecordNullable<Pick<ToolCategory, 'name' | 'code' | 'enabled'>>;

    type ToolCategoryOperateParams = Pick<ToolCategory, 'name' | 'code' | 'sort' | 'enabled'> &
      Partial<Pick<ToolCategory, 'id'>>;

    type Tool = Common.CommonRecord<{
      categoryId: number;
      categoryCode: string;
      key: string;
      label: string;
      icon: string;
      coverUrl: string;
      bg: string;
      preview: string;
      art: string;
      url: string;
      type: string;
      description: string;
      introTitle: string;
      introContent: string;
      paramsSchema: string;
      costPoints: number;
      sort: number;
      isHot: boolean;
      new: boolean;
      hd: boolean;
      vipOnly: boolean;
      requiredMemberType: string;
    }>;

    type ToolSearchParams = CommonType.RecordNullable<
      Pick<Tool, 'key' | 'label' | 'type' | 'categoryCode' | 'status'> &
        Partial<Pick<Tool, 'isHot' | 'new' | 'vipOnly'>> &
        CommonSearchParams
    >;

    type ToolList = Common.PaginatingQueryRecord<Tool>;

    type ToolOperateParams = Pick<
      Tool,
      | 'categoryId'
      | 'categoryCode'
      | 'key'
      | 'label'
      | 'icon'
      | 'coverUrl'
      | 'bg'
      | 'preview'
      | 'art'
      | 'url'
      | 'type'
      | 'description'
      | 'introTitle'
      | 'introContent'
      | 'paramsSchema'
      | 'costPoints'
      | 'sort'
      | 'isHot'
      | 'new'
      | 'hd'
      | 'vipOnly'
      | 'requiredMemberType'
      | 'status'
    > &
      Partial<Pick<Tool, 'id'>>;

    type ContentMediaUploadUsage = 'tool-cover' | 'template-cover' | 'template-preview';

    type ContentMediaUploadTokenParams = {
      fileName: string;
      mimeType: string;
      sizeBytes: number;
      usage: ContentMediaUploadUsage;
    };

    type ContentMediaUploadToken = {
      uploadUrl: string;
      method: 'POST' | 'PUT';
      fieldName: string;
      objectKey: string;
      url?: string;
      expiresIn?: number;
      maxSizeBytes: number;
      allowedMimeTypes: string[];
      headers: Record<string, string>;
    };

    type ContentMediaUploadResult = {
      url: string;
      path?: string;
      assetType: string;
      mimeType: string;
      sizeBytes: number;
    };

    type Template = Common.CommonRecord<{
      categoryId: number;
      categoryCode: string;
      key: string;
      title: string;
      category: string;
      tone: string;
      variant: string;
      coverUrl: string;
      previewUrls: string;
      taskType: string;
      promptTemplate: string;
      materialSchema: string;
      tags: string;
      free: boolean;
      vipOnly: boolean;
      requiredMemberType: string;
      useCount: number;
      sort: number;
    }>;

    type TemplateSearchParams = CommonType.RecordNullable<
      Pick<Template, 'key' | 'title' | 'category' | 'categoryCode' | 'status'> &
        Partial<Pick<Template, 'free' | 'vipOnly'>> &
        CommonSearchParams
    >;

    type TemplateList = Common.PaginatingQueryRecord<Template>;

    type TemplateCategory = {
      id: number;
      name: string;
      code: string;
      sort: number;
      enabled: boolean;
      createdAt: string;
      updatedAt: string;
    };

    type TemplateCategorySearchParams = CommonType.RecordNullable<Pick<TemplateCategory, 'name' | 'code' | 'enabled'>>;

    type TemplateCategoryOperateParams = Pick<TemplateCategory, 'name' | 'code' | 'sort' | 'enabled'> &
      Partial<Pick<TemplateCategory, 'id'>>;

    type TemplateOperateParams = Pick<
      Template,
      | 'categoryId'
      | 'categoryCode'
      | 'key'
      | 'title'
      | 'category'
      | 'tone'
      | 'variant'
      | 'coverUrl'
      | 'previewUrls'
      | 'taskType'
      | 'promptTemplate'
      | 'materialSchema'
      | 'free'
      | 'vipOnly'
      | 'requiredMemberType'
      | 'useCount'
      | 'sort'
      | 'status'
    > &
      Partial<Pick<Template, 'id'>> & {
        tags: string[];
      };

    type VIPPlan = Common.CommonRecord<{
      key: string;
      name: string;
      memberType: string;
      priceCents: number;
      originalPriceCents: number;
      durationDays: number;
      points: number;
      unit: string;
      tag: string;
      trialDays: number;
      trialPriceCents: number;
      autoRenewPriceCents: number;
      benefits?: string[];
      sort: number;
    }>;

    type VIPPlanSearchParams = CommonType.RecordNullable<
      Pick<VIPPlan, 'key' | 'name' | 'memberType' | 'status'> & CommonSearchParams
    >;

    type VIPPlanList = Common.PaginatingQueryRecord<VIPPlan>;

    type VIPPlanOperateParams = Pick<
      VIPPlan,
      | 'key'
      | 'name'
      | 'memberType'
      | 'priceCents'
      | 'originalPriceCents'
      | 'durationDays'
      | 'points'
      | 'unit'
      | 'tag'
      | 'trialDays'
      | 'trialPriceCents'
      | 'autoRenewPriceCents'
      | 'benefits'
      | 'sort'
      | 'status'
    > &
      Partial<Pick<VIPPlan, 'id'>>;

    type VIPOrderStatus = 'pending' | 'paid' | 'closed';

    type VIPRefundStatus = 'none' | 'pending' | 'refunded' | 'failed' | string;

    type VIPOrder = {
      id: number;
      orderNo: string;
      userId: number;
      planId: number;
      payChannel: string;
      amountCents: number;
      status: VIPOrderStatus;
      transactionId: string;
      payerAccount: string;
      refundStatus: VIPRefundStatus;
      refundNo: string;
      refundId: string;
      refundAmountCents: number;
      refundReason: string;
      paidAt: string | null;
      refundedAt: string | null;
      createdAt: string;
      updatedAt: string;
      plan?: VIPPlan;
    };

    type VIPOrderSearchParams = CommonType.RecordNullable<
      Pick<VIPOrder, 'orderNo' | 'userId' | 'planId' | 'payChannel' | 'status' | 'refundStatus'> & CommonSearchParams
    >;

    type VIPOrderExportParams = CommonType.RecordNullable<
      Pick<VIPOrder, 'orderNo' | 'userId' | 'planId' | 'payChannel' | 'status' | 'refundStatus'>
    >;

    type VIPOrderCloseExpiredParams = {
      expireHours: number;
    };

    type VIPOrderCloseExpiredResult = {
      closed: number;
      expireHours: number;
      before: string;
    };

    type VIPOrderPaymentQuery = {
      channel: string;
      orderNo: string;
      transactionId: string;
      payerAccount: string;
      amountCents: number;
      tradeStatus: string;
      paid: boolean;
      paidAt?: string;
    };

    type VIPOrderPaymentSyncResult = {
      order: VIPOrder;
      query?: VIPOrderPaymentQuery;
      applied: boolean;
      membership?: Membership;
      points?: UserPointsAccount;
    };

    type VIPOrderRefundParams = {
      reason: string;
    };

    type VIPOrderRefundProviderResult = {
      channel: string;
      orderNo: string;
      refundNo: string;
      refundId: string;
      refundStatus: VIPRefundStatus;
      amountCents: number;
      refundedAt?: string;
    };

    type VIPOrderRefundResult = {
      order: VIPOrder;
      refund?: VIPOrderRefundProviderResult;
    };

    type VIPOrderRefundSyncResult = {
      order: VIPOrder;
      refund?: VIPOrderRefundProviderResult;
      applied: boolean;
    };

    type VIPOrderPaymentReconcileParams = {
      limit: number;
      payChannel?: string | null;
      before?: string | null;
    };

    type VIPOrderPaymentReconcileRecord = {
      orderNo: string;
      payChannel: string;
      userId: number;
      amountCents: number;
      query?: VIPOrderPaymentQuery;
      applied: boolean;
      error?: string;
    };

    type VIPOrderPaymentReconcileResult = {
      checked: number;
      applied: number;
      unpaid: number;
      failed: number;
      limit: number;
      before?: string;
      records: VIPOrderPaymentReconcileRecord[];
      startedAt: string;
      endedAt: string;
    };

    type VIPOrderList = Common.PaginatingQueryRecord<VIPOrder>;

    type MembershipStatus = 'active' | 'expired';

    type Membership = {
      id: number;
      userId: number;
      level: string;
      planId: number;
      startedAt: string;
      expireAt: string;
      status: MembershipStatus;
      createdAt: string;
      updatedAt: string;
      plan?: VIPPlan;
    };

    type MembershipSearchParams = CommonType.RecordNullable<
      Pick<Membership, 'userId' | 'level' | 'planId' | 'status'> & CommonSearchParams
    >;

    type MembershipExpireSyncResult = {
      expired: number;
      before: string;
    };

    type MembershipList = Common.PaginatingQueryRecord<Membership>;

    type AssetType = 'text' | 'image' | 'video' | 'audio' | 'file';

    type AssetSourceType = 'ai_task' | 'ai_task_suite' | 'upload' | string;

    type AssetAuditStatus = 'pending' | 'approved' | 'rejected';

    type Asset = {
      id: number;
      userId: number;
      assetType: AssetType;
      sourceType: AssetSourceType;
      sourceId: number;
      title: string;
      url: string;
      thumbUrl: string;
      metadata: string;
      visibility: string;
      auditStatus: AssetAuditStatus;
      auditRemark: string;
      auditedAt: string | null;
      auditedBy: number;
      deletedAt: string | null;
      createdAt: string;
      updatedAt: string;
    };

    type AssetSearchParams = CommonType.RecordNullable<
      Pick<Asset, 'userId' | 'assetType' | 'sourceType' | 'title' | 'auditStatus'> &
        Partial<{
          includeDeleted: boolean;
          deletedOnly: boolean;
        }> &
        CommonSearchParams
    >;

    type AssetList = Common.PaginatingQueryRecord<Asset>;

    type AssetExportParams = CommonType.RecordNullable<
      Pick<Asset, 'userId' | 'assetType' | 'sourceType' | 'title' | 'auditStatus'> &
        Partial<{
          includeDeleted: boolean;
          deletedOnly: boolean;
        }>
    >;

    type AssetCleanupParams = {
      retentionDays: number;
      limit: number;
      physicalDelete: boolean;
    };

    type AssetCleanupResult = {
      scanned: number;
      deleted: number;
      physicalDeleted: number;
      physicalSkipped: number;
      physicalFailed: number;
      cutoff: string;
      errors: string[];
    };

    type AssetAuditParams = {
      ids: number[];
      status: Exclude<AssetAuditStatus, 'pending'>;
      remark: string;
    };

    type FeedbackStatus = 'pending' | 'handled';
    type FeedbackExternalStatus = '' | 'sent' | 'failed' | 'skipped';

    type Feedback = {
      id: number;
      userId: number;
      content: string;
      images: string;
      contact: string;
      status: FeedbackStatus;
      reply: string;
      handledBy: number;
      handledAt: string | null;
      externalChannel: string;
      externalStatus: FeedbackExternalStatus;
      externalError: string;
      externalSentAt: string | null;
      createdAt: string;
      updatedAt: string;
    };

    type FeedbackSearchParams = CommonType.RecordNullable<
      Pick<Feedback, 'id' | 'userId' | 'status'> & CommonSearchParams
    >;

    type FeedbackList = Common.PaginatingQueryRecord<Feedback>;

    type FeedbackHandleParams = {
      reply: string;
    };

    type FeedbackSubscribeRetryResult = {
      scanned: number;
      retried: number;
      sent: number;
      failed: number;
      skipped: number;
      startedAt: string;
      records: {
        notificationId: number;
        feedbackId: number;
        userId: number;
        status: FeedbackExternalStatus;
        error: string;
      }[];
    };

    type InviteRewardStatus = 'pending' | 'granted' | 'blocked';

    type InviteRelation = {
      id: number;
      inviterId: number;
      inviteeId: number;
      inviteCode: string;
      bindIp: string;
      deviceFingerprint: string;
      rewardStatus: InviteRewardStatus;
      rewardBlockReason: string;
      createdAt: string;
    };

    type InviteSearchParams = CommonSearchParams;

    type InviteList = Common.PaginatingQueryRecord<InviteRelation>;

    type InviteRewardRule = {
      id: number;
      name: string;
      rewardPoints: number;
      bindWindowDays: number;
      dailyRewardLimit: number;
      dailyIpRewardLimit: number;
      dailyDeviceRewardLimit: number;
      dailyPayerAccountLimit: number;
      blockedIps: string;
      blockedUserIds: string;
      blockedPhones: string;
      blockedDeviceFingerprints: string;
      blockedPayerAccounts: string;
      blockSamePhone: boolean;
      blockSamePayerAccount: boolean;
      requireInviterPaidVipOrder: boolean;
      enabled: boolean;
      createdAt: string;
      updatedAt: string;
    };

    type InviteRewardRuleOperateParams = Pick<
      InviteRewardRule,
      | 'rewardPoints'
      | 'bindWindowDays'
      | 'dailyRewardLimit'
      | 'dailyIpRewardLimit'
      | 'dailyDeviceRewardLimit'
      | 'dailyPayerAccountLimit'
      | 'blockedIps'
      | 'blockedUserIds'
      | 'blockedPhones'
      | 'blockedDeviceFingerprints'
      | 'blockedPayerAccounts'
      | 'blockSamePhone'
      | 'blockSamePayerAccount'
      | 'requireInviterPaidVipOrder'
      | 'enabled'
    >;

    type DashboardSummary = {
      users: number;
      memberships: number;
      paidOrders: number;
      revenueCents: number;
      grossRevenueCents: number;
      refundCents: number;
      aiTasks: number;
      aiSuccessTasks: number;
      aiFailedTasks: number;
      aiSuccessRate: number;
      providerCost: number;
      avgLatencyMs: number;
      feedbackPending: number;
    };

    type DashboardTrend = {
      date: string;
      newUsers: number;
      paidOrders: number;
      revenueCents: number;
      grossRevenueCents: number;
      refundCents: number;
      aiTasks: number;
      aiSuccessTasks: number;
      providerCost: number;
    };

    type ProductionCheckStatus = 'ok' | 'warn' | 'fail';

    type ProductionCheckItem = {
      key: string;
      label: string;
      status: ProductionCheckStatus;
      message: string;
    };

    type ProductionCheckReport = {
      status: ProductionCheckStatus;
      mode: string;
      checkedAt: string;
      items: ProductionCheckItem[];
    };

    type SettingProbeResult = {
      ok: boolean;
      status: ProductionCheckStatus;
      message: string;
      checkedAt: string;
      items?: string[];
    };

    type MiniappConfig = {
      appId: string;
      appName: string;
      principalName: string;
      environment: string;
      appSecret?: string;
      hasAppSecret: boolean;
      appSecretMasked: string;
      code2SessionUrl: string;
      allowMockLogin: boolean;
      httpTimeoutSeconds: number;
      code2SessionMaxRetries: number;
      requestDomains: string;
      uploadDomains: string;
      downloadDomains: string;
      socketDomains: string;
      enableSubscribeMessage: boolean;
      feedbackReplyTemplateId: string;
      enableInvite: boolean;
      enableMembership: boolean;
      enableAiTools: boolean;
    };

    type MiniappConfigOperateParams = MiniappConfig;

    type PaymentProviderConfig = {
      enabled: boolean;
      protocol: string;
      appId: string;
      merchant: string;
      mchId: string;
      secret?: string;
      hasSecret: boolean;
      secretMasked: string;
      notifyUrl: string;
      allowUnsignedDevNotify: boolean;
      notifyToleranceSeconds: number;
      certificateSerialNo: string;
      privateKeyPath: string;
      privateKeyPem?: string;
      hasPrivateKeyPem: boolean;
      privateKeyPemMasked: string;
      apiV3Key?: string;
      hasApiV3Key: boolean;
      apiV3KeyMasked: string;
      baseUrl: string;
      platformSerialNo: string;
      platformCertPath: string;
      platformCertPem?: string;
      hasPlatformCertPem: boolean;
      platformCertPemMasked: string;
      platformPublicKeyPath: string;
      platformPublicKeyPem?: string;
      hasPlatformPublicKeyPem: boolean;
      platformPublicKeyPemMasked: string;
    };

    type PaymentConfig = {
      defaultChannel: string;
      wechat: PaymentProviderConfig;
      alipay: PaymentProviderConfig;
    };

    type PaymentConfigOperateParams = PaymentConfig;

    type StorageConfig = {
      storageDriver: string;
      storagePublicUrl: string;
      storageEndpoint: string;
      storageBucket: string;
      storageRegion: string;
      storageAccessKey?: string;
      hasStorageAccessKey: boolean;
      storageAccessKeyMasked: string;
      storageSecretKey?: string;
      hasStorageSecretKey: boolean;
      storageSecretKeyMasked: string;
      storageForcePathStyle: boolean;
      storagePresignExpiresSeconds: number;
      storageLifecycleEnabled: boolean;
      storageLifecycleRetentionDays: number;
      maxImageSizeMb: number;
      maxVideoSizeMb: number;
      productionCheckStatus: ProductionCheckStatus;
    };

    type StorageConfigOperateParams = StorageConfig;

    type SystemSetting = {
      appTitle: string;
      logoUrl: string;
      footerText: string;
      defaultLanguage: string;
      passwordMinLength: number;
      passwordRequireLetter: boolean;
      passwordRequireNumber: boolean;
      loginFailureLimit: number;
      loginLockMinutes: number;
      auditRetentionDays: number;
      auditMaskSensitiveFields: boolean;
      contentSafetyEnabled: boolean;
      contentSafetyProvider: string;
      contentSafetyEndpoint: string;
      contentSafetySecret?: string;
      hasContentSafetySecret: boolean;
      contentSafetySecretMasked: string;
      contentSafetyTimeoutMs: number;
      contentSafetyWords: string[];
      storageDriver: string;
      storagePublicUrl: string;
      storageEndpoint: string;
      storageBucket: string;
      storageRegion: string;
      storageAccessKey?: string;
      hasStorageAccessKey: boolean;
      storageAccessKeyMasked: string;
      storageSecretKey?: string;
      hasStorageSecretKey: boolean;
      storageSecretKeyMasked: string;
      storageForcePathStyle: boolean;
      storagePresignExpiresSeconds: number;
      storageLifecycleEnabled: boolean;
      storageLifecycleRetentionDays: number;
      maxImageSizeMb: number;
      maxVideoSizeMb: number;
      allowedOrigins: string[];
      trustedProxies: string[];
      jwtExpireHour: number;
      productionCheckStatus: ProductionCheckStatus;
    };

    type SystemSettingOperateParams = SystemSetting;

    type AuditLog = {
      id: number;
      adminUserId: number;
      adminUserName: string;
      action: string;
      resourceType: string;
      resourceId: string;
      requestPath: string;
      requestMethod: string;
      requestBody: string;
      ip: string;
      userAgent: string;
      createdAt: string;
    };

    type AuditLogSearchParams = CommonType.RecordNullable<
      Pick<AuditLog, 'adminUserName' | 'action' | 'resourceType'> & CommonSearchParams
    >;

    type AuditLogExportParams = CommonType.RecordNullable<Pick<AuditLog, 'adminUserName' | 'action' | 'resourceType'>>;

    type AuditLogCleanupParams = {
      retentionDays: number;
    };

    type AuditLogCleanupResult = {
      deleted: number;
      retentionDays: number;
      before: string;
    };

    type AuditLogList = Common.PaginatingQueryRecord<AuditLog>;

    type AITaskStatus = 'pending' | 'processing' | 'succeeded' | 'failed' | 'canceled';

    type AITaskType = 'text_gen' | 'image_gen' | 'video_gen' | 'tts' | 'quality_repair';

    type AITaskRefundStatus = 'none' | 'pending' | 'refunded' | string;

    type AIProviderHealthStatus = 'healthy' | 'degraded' | 'down';

    type AIProvider = {
      id: number;
      name: string;
      capability: AITaskType;
      channelType: string;
      baseURL: string;
      apiKeyMasked: string;
      modelName: string;
      timeoutMs: number;
      rateLimitQps: number;
      configJson: string;
      secretRef: string;
      costPerCall: number;
      priority: number;
      enabled: boolean;
      healthStatus: AIProviderHealthStatus;
      recentFailRate: number;
      lastTestAt: string | null;
      lastHealthCheck: string | null;
      createdAt: string;
      updatedAt: string;
    };

    type AIProviderSearchParams = CommonType.RecordNullable<
      Pick<AIProvider, 'name' | 'capability' | 'channelType' | 'healthStatus'> & CommonSearchParams
    >;

    type AIProviderList = Common.PaginatingQueryRecord<AIProvider>;

    type CommerceSuiteReadinessItem = {
      key: string;
      label: string;
      status: ProductionCheckStatus;
      message: string;
      action?: string;
    };

    type CommerceSuiteReadinessReport = {
      status: ProductionCheckStatus;
      ready: boolean;
      enabledTextCount: number;
      enabledImageCount: number;
      enabledMockCount: number;
      enabledImageModels: string[];
      items: CommerceSuiteReadinessItem[];
    };

    type AIProviderOperateParams = Pick<
      AIProvider,
      | 'name'
      | 'capability'
      | 'channelType'
      | 'baseURL'
      | 'modelName'
      | 'timeoutMs'
      | 'rateLimitQps'
      | 'configJson'
      | 'secretRef'
      | 'costPerCall'
      | 'priority'
      | 'enabled'
      | 'healthStatus'
    > & {
      id?: number;
      apiKey?: string;
    };

    type AIProviderProbeMode = 'auto' | 'text' | 'image_single' | 'image_reference';

    type AIProviderProbeParams = {
      probeMode?: AIProviderProbeMode;
    };

    type AIProviderProbeResult = {
      providerId: number;
      providerName: string;
      capability: AITaskType;
      probeMode: AIProviderProbeMode | string;
      healthStatus: AIProviderHealthStatus;
      success: boolean;
      latencyMs: number;
      actualCost: number;
      resultUrl?: string;
      outputPreview?: string;
      errorCode?: string;
      errorMessage?: string;
      providerTaskId?: string;
    };

    type AIProviderModelInfo = {
      id: string;
      name: string;
      capability?: string;
    };

    type AITask = {
      id: number;
      userId: number;
      taskType: AITaskType;
      toolCode: string;
      providerId: number;
      providerTaskId: string;
      status: AITaskStatus;
      inputParams: string;
      inputAssets: string;
      outputAssets: string;
      resultUrl: string;
      costPoints: number;
      progress: number;
      refundStatus: AITaskRefundStatus;
      errorMsg: string;
      startedAt: string | null;
      finishedAt: string | null;
      createdAt: string;
      updatedAt: string;
    };

    type AITaskSearchParams = CommonType.RecordNullable<
      Pick<AITask, 'id' | 'taskType' | 'toolCode' | 'status' | 'providerId' | 'userId'> & CommonSearchParams
    >;

    type AITaskList = Common.PaginatingQueryRecord<AITask>;

    type AITaskEvent = {
      id: number;
      taskId: number;
      eventType: string;
      message: string;
      payload: string;
      createdAt: string;
    };

    type ProviderCallLog = {
      id: number;
      taskId: number;
      providerId: number;
      requestId: string;
      providerTaskId: string;
      callType: string;
      resultUrl: string;
      suiteIndex: number;
      suiteTotal: number;
      suiteKey: string;
      suiteLabel: string;
      channelType: string;
      actualCost: number;
      pointsCharged: number;
      latencyMs: number;
      success: boolean;
      errorCode: string;
      errorMessage: string;
      errorCategory: string;
      errorCategoryLabel: string;
      errorSuggestion: string;
      inputTokens: number;
      outputTokens: number;
      createdAt: string;
    };

    type ProviderCallLogSearchParams = CommonType.RecordNullable<
      Pick<
        ProviderCallLog,
        'id' | 'taskId' | 'providerId' | 'channelType' | 'callType' | 'suiteIndex' | 'success' | 'errorCategory'
      > &
        CommonSearchParams
    >;

    type ProviderCallLogList = Common.PaginatingQueryRecord<ProviderCallLog>;

    type CommerceSuiteCostSummaryParams = CommonType.RecordNullable<{
      days: number;
      limit: number;
      taskId: number;
      providerId: number;
    }>;

    type CommerceSuiteCostOverview = {
      taskCount: number;
      suiteCallCount: number;
      suiteSuccessCount: number;
      suiteFailedCount: number;
      providerCost: number;
      pointsCharged: number;
      avgLatencyMs: number;
      avgProviderCost: number;
      avgPointsPerTask: number;
      costPerPoint: number;
      providerTaskCount: number;
      summaryRecordCount: number;
      riskTaskCount: number;
      highCostTaskCount: number;
      failedTaskCount: number;
    };

    type CommerceSuiteCostLabelRow = {
      suiteKey: string;
      suiteLabel: string;
      callCount: number;
      successCount: number;
      failedCount: number;
      providerCost: number;
      avgLatencyMs: number;
      lastCreatedAt: string;
      riskLevel: string;
      riskReasons: string;
    };

    type CommerceSuiteCostTaskRow = {
      taskId: number;
      userId: number;
      status: AITaskStatus;
      suiteTotal: number;
      suiteCallCount: number;
      suiteSuccessCount: number;
      suiteFailedCount: number;
      providerCost: number;
      pointsCharged: number;
      providerCount: number;
      avgLatencyMs: number;
      createdAt: string;
      lastCallAt: string;
      riskLevel: string;
      riskReasons: string;
    };

    type CommerceSuiteCostSummary = {
      days: number;
      since: string;
      generatedAt: string;
      overview: CommerceSuiteCostOverview;
      bySuiteLabel: CommerceSuiteCostLabelRow[];
      recentTasks: CommerceSuiteCostTaskRow[];
      riskTasks: CommerceSuiteCostTaskRow[];
    };

    type AITaskDetail = {
      task: AITask;
      provider: AIProvider | null;
      events: AITaskEvent[];
      callLogs: ProviderCallLog[];
      pointsLedgers: UserPointsLedger[];
      inputAssets: Asset[];
      outputAssets: Asset[];
      generatedAt: string;
    };

    type AITaskRefundParams = {
      remark: string;
    };

    type AITaskRetryParams = {
      remark: string;
    };

    type AITaskSuiteItemRetryParams = {
      suiteIndex: number;
      remark: string;
    };
  }
}
