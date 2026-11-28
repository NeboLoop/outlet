import webapi from "./gocliRequest"
import * as components from "./outletComponents"
export * from "./outletComponents"

/**
 * @description 
 */
export function listMCPAPIKeys() {
	return webapi.get<components.ListMCPAPIKeysResponse>(`/api/admin/api-keys`)
}

/**
 * @description 
 * @param req
 */
export function createMCPAPIKey(req: components.CreateMCPAPIKeyRequest) {
	return webapi.post<components.CreateMCPAPIKeyResponse>(`/api/admin/api-keys`, req)
}

/**
 * @description 
 * @param params
 */
export function revokeMCPAPIKey(params: components.RevokeMCPAPIKeyRequestParams, id: string) {
	return webapi.delete<components.RevokeMCPAPIKeyResponse>(`/api/admin/api-keys/${id}`, params)
}

/**
 * @description "Accept an invitation to a brand as the signed-in person (the invitation's email must be theirs)"
 * @param req
 */
export function acceptInvitation(req: components.AcceptInvitationRequest) {
	return webapi.post<components.Response>(`/api/admin/auth/accept-invitation`, req)
}

/**
 * @description 
 */
export function logout() {
	return webapi.post<components.AnalyticsResponse>(`/api/admin/auth/logout`)
}

/**
 * @description 
 */
export function getCurrentUser() {
	return webapi.get<components.UserInfo>(`/api/admin/auth/me`)
}

/**
 * @description 
 * @param req
 */
export function createBackup(req: components.CreateBackupRequest) {
	return webapi.post<components.CreateBackupResponse>(`/api/admin/backup`, req)
}

/**
 * @description 
 * @param params
 */
export function listBackups(params: components.ListBackupsRequestParams) {
	return webapi.get<components.ListBackupsResponse>(`/api/admin/backup`, params)
}

/**
 * @description 
 * @param params
 */
export function getBackup(params: components.GetBackupRequestParams, id: string) {
	return webapi.get<components.BackupInfo>(`/api/admin/backup/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function deleteBackup(params: components.DeleteBackupRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/backup/${id}`, params)
}

/**
 * @description 
 */
export function getBackupSettings() {
	return webapi.get<components.BackupSettingsResponse>(`/api/admin/backup/settings`)
}

/**
 * @description 
 * @param req
 */
export function updateBackupSettings(req: components.BackupSettingsRequest) {
	return webapi.put<components.BackupSettingsResponse>(`/api/admin/backup/settings`, req)
}

/**
 * @description 
 * @param params
 */
export function listBlockedDomains(params: components.ListBlockedDomainsRequestParams) {
	return webapi.get<components.ListBlockedDomainsResponse>(`/api/admin/blocked-domains`, params)
}

/**
 * @description 
 * @param req
 */
export function createBlockedDomain(req: components.CreateBlockedDomainRequest) {
	return webapi.post<components.BlockedDomainInfo>(`/api/admin/blocked-domains`, req)
}

/**
 * @description 
 * @param params
 */
export function deleteBlockedDomain(params: components.DeleteBlockedDomainRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/blocked-domains/${id}`, params)
}

/**
 * @description 
 * @param req
 */
export function bulkBlockDomains(req: components.BulkBlockDomainsRequest) {
	return webapi.post<components.BulkBlockDomainsResponse>(`/api/admin/blocked-domains/bulk`, req)
}

/**
 * @description 
 * @param params
 */
export function listSuppressedEmails(params: components.ListSuppressedEmailsRequestParams) {
	return webapi.get<components.ListSuppressedEmailsResponse>(`/api/admin/suppression-list`, params)
}

/**
 * @description 
 * @param req
 */
export function addSuppressedEmail(req: components.AddSuppressedEmailRequest) {
	return webapi.post<components.SuppressedEmailInfo>(`/api/admin/suppression-list`, req)
}

/**
 * @description 
 */
export function clearSuppressionList() {
	return webapi.delete<components.Response>(`/api/admin/suppression-list`)
}

/**
 * @description 
 * @param params
 */
export function deleteSuppressedEmail(params: components.DeleteSuppressedEmailRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/suppression-list/${id}`, params)
}

/**
 * @description 
 * @param req
 */
export function bulkSuppressEmails(req: components.BulkSuppressEmailsRequest) {
	return webapi.post<components.BulkSuppressEmailsResponse>(`/api/admin/suppression-list/bulk`, req)
}

/**
 * @description 
 * @param params
 */
export function listCampaigns(params: components.ListCampaignsRequestParams) {
	return webapi.get<components.ListCampaignsResponse>(`/api/admin/campaigns`, params)
}

/**
 * @description 
 * @param req
 */
export function createCampaign(req: components.CreateCampaignRequest) {
	return webapi.post<components.CampaignInfo>(`/api/admin/campaigns`, req)
}

/**
 * @description 
 * @param params
 */
export function getCampaign(params: components.GetCampaignRequestParams, id: string) {
	return webapi.get<components.CampaignInfo>(`/api/admin/campaigns/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateCampaign(params: components.UpdateCampaignRequestParams, req: components.UpdateCampaignRequest, id: string) {
	return webapi.put<components.CampaignInfo>(`/api/admin/campaigns/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteCampaign(params: components.DeleteCampaignRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/campaigns/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function scheduleCampaign(params: components.ScheduleCampaignRequestParams, req: components.ScheduleCampaignRequest, id: string) {
	return webapi.post<components.CampaignInfo>(`/api/admin/campaigns/${id}/schedule`, params, req)
}

/**
 * @description 
 * @param params
 */
export function sendCampaignNow(params: components.SendCampaignNowRequestParams, id: string) {
	return webapi.post<components.CampaignInfo>(`/api/admin/campaigns/${id}/send`, params)
}

/**
 * @description 
 * @param params
 */
export function getCampaignStats(params: components.GetCampaignRequestParams, id: string) {
	return webapi.get<components.CampaignStatsResponse>(`/api/admin/campaigns/${id}/stats`, params)
}

/**
 * @description "Send a test of a campaign to one address, built as a real send is (design, merge tags, unsubscribe link)"
 * @param req
 */
export function sendCampaignTest(req: components.SendCampaignTestRequest) {
	return webapi.post<components.Response>(`/api/admin/campaigns/test`, req)
}

/**
 * @description 
 * @param params
 */
export function listEmailDesigns(params: components.ListEmailDesignsRequestParams) {
	return webapi.get<components.ListEmailDesignsResponse>(`/api/admin/email-designs`, params)
}

/**
 * @description 
 * @param req
 */
export function createEmailDesign(req: components.CreateEmailDesignRequest) {
	return webapi.post<components.EmailDesignInfo>(`/api/admin/email-designs`, req)
}

/**
 * @description 
 * @param params
 */
export function getEmailDesign(params: components.GetEmailDesignRequestParams, id: string) {
	return webapi.get<components.EmailDesignInfo>(`/api/admin/email-designs/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateEmailDesign(params: components.UpdateEmailDesignRequestParams, req: components.UpdateEmailDesignRequest, id: string) {
	return webapi.put<components.EmailDesignInfo>(`/api/admin/email-designs/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteEmailDesign(params: components.DeleteEmailDesignRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/email-designs/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function listDomainIdentities(params: components.ListDomainIdentitiesRequestParams, org_id: string) {
	return webapi.get<components.ListDomainIdentitiesResponse>(`/api/admin/organizations/${org_id}/domain-identities`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function createDomainIdentity(params: components.CreateDomainIdentityRequestParams, req: components.CreateDomainIdentityRequest, org_id: string) {
	return webapi.post<components.DomainIdentityInfo>(`/api/admin/organizations/${org_id}/domain-identities`, params, req)
}

/**
 * @description 
 * @param params
 */
export function getDomainIdentity(params: components.GetDomainIdentityRequestParams, org_id: string, id: string) {
	return webapi.get<components.DomainIdentityInfo>(`/api/admin/organizations/${org_id}/domain-identities/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function deleteDomainIdentity(params: components.DeleteDomainIdentityRequestParams, org_id: string, id: string) {
	return webapi.delete<components.Response>(`/api/admin/organizations/${org_id}/domain-identities/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function refreshDomainIdentity(params: components.RefreshDomainIdentityRequestParams, org_id: string, id: string) {
	return webapi.post<components.DomainIdentityInfo>(`/api/admin/organizations/${org_id}/domain-identities/${id}/refresh`, params)
}

/**
 * @description 
 * @param params
 */
export function getOrgEmailConfig(params: components.GetOrgEmailConfigRequestParams, org_id: string) {
	return webapi.get<components.OrgEmailConfigInfo>(`/api/admin/organizations/${org_id}/email-config`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateOrgEmailConfig(params: components.UpdateOrgEmailConfigRequestParams, req: components.UpdateOrgEmailConfigRequest, org_id: string) {
	return webapi.put<components.OrgEmailConfigInfo>(`/api/admin/organizations/${org_id}/email-config`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function detectSESQuota(params: components.DetectSESQuotaRequestParams, req: components.DetectSESQuotaRequest, org_id: string) {
	return webapi.post<components.SESQuotaResponse>(`/api/admin/organizations/${org_id}/email-config/detect-quota`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function deleteContactData(params: components.GDPRDeleteRequestParams, req: components.GDPRDeleteRequest, contact_id: string) {
	return webapi.delete<components.GDPRDeleteResponse>(`/api/admin/gdpr/contacts/${contact_id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function getContactConsent(params: components.GDPRConsentRequestParams, contact_id: string) {
	return webapi.get<components.GDPRConsentInfo>(`/api/admin/gdpr/contacts/${contact_id}/consent`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateContactConsent(params: components.UpdateGDPRConsentRequestParams, req: components.UpdateGDPRConsentRequest, contact_id: string) {
	return webapi.put<components.GDPRConsentInfo>(`/api/admin/gdpr/contacts/${contact_id}/consent`, params, req)
}

/**
 * @description 
 * @param params
 */
export function exportContactData(params: components.GDPRExportRequestParams, contact_id: string) {
	return webapi.post<components.GDPRExportResponse>(`/api/admin/gdpr/contacts/${contact_id}/export`, params)
}

/**
 * @description 
 * @param params
 */
export function lookupContact(params: components.GDPRLookupRequestParams) {
	return webapi.get<components.GDPRLookupResponse>(`/api/admin/gdpr/contacts/lookup`, params)
}

/**
 * @description 
 * @param req
 */
export function housekeepingInactive(req: components.HousekeepingInactiveRequest) {
	return webapi.post<components.HousekeepingResponse>(`/api/admin/housekeeping/inactive`, req)
}

/**
 * @description 
 * @param req
 */
export function housekeepingUnconfirmed(req: components.HousekeepingUnconfirmedRequest) {
	return webapi.post<components.HousekeepingResponse>(`/api/admin/housekeeping/unconfirmed`, req)
}

/**
 * @description 
 * @param params
 */
export function listImportJobs(params: components.ListImportJobsRequestParams) {
	return webapi.get<components.ListImportJobsResponse>(`/api/admin/import-jobs`, params)
}

/**
 * @description 
 * @param params
 */
export function getImportJob(params: components.GetImportJobRequestParams, id: string) {
	return webapi.get<components.ImportJobInfo>(`/api/admin/import-jobs/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function cancelImportJob(params: components.CancelImportJobRequestParams, id: string) {
	return webapi.post<components.Response>(`/api/admin/import-jobs/${id}/cancel`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function importListSubscribers(params: components.ImportListSubscribersRequestParams, req: components.ImportListSubscribersRequest, id: string) {
	return webapi.post<components.ImportJobInfo>(`/api/admin/lists/${id}/import`, params, req)
}

/**
 * @description 
 * @param params
 */
export function getEmailDashboardStats(params: components.EmailDashboardStatsRequestParams) {
	return webapi.get<components.EmailDashboardStatsResponse>(`/api/admin/email-stats`, params)
}

/**
 * @description 
 * @param params
 */
export function listLists(params: components.ListListsRequestParams) {
	return webapi.get<components.ListListsResponse>(`/api/admin/lists`, params)
}

/**
 * @description 
 * @param req
 */
export function createList(req: components.CreateListRequest) {
	return webapi.post<components.ListInfo>(`/api/admin/lists`, req)
}

/**
 * @description 
 * @param params
 */
export function getList(params: components.GetListRequestParams, id: string) {
	return webapi.get<components.ListInfo>(`/api/admin/lists/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateList(params: components.UpdateListRequestParams, req: components.UpdateListRequest, id: string) {
	return webapi.put<components.ListInfo>(`/api/admin/lists/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteList(params: components.DeleteListRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/lists/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function getListEmbedCode(params: components.GetEmbedCodeRequestParams, id: string) {
	return webapi.get<components.EmbedCodeResponse>(`/api/admin/lists/${id}/embed-code`, params)
}

/**
 * @description 
 * @param params
 */
export function getListStats(params: components.GetListRequestParams, id: string) {
	return webapi.get<components.ListStatsResponse>(`/api/admin/lists/${id}/stats`, params)
}

/**
 * @description 
 * @param params
 */
export function listListSubscribers(params: components.ListSubscribersRequestParams, id: string) {
	return webapi.get<components.ListSubscribersResponse>(`/api/admin/lists/${id}/subscribers`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function addListSubscriber(params: components.AddListSubscriberRequestParams, req: components.AddListSubscriberRequest, id: string) {
	return webapi.post<components.Response>(`/api/admin/lists/${id}/subscribers`, params, req)
}

/**
 * @description 
 * @param params
 */
export function removeListSubscriber(params: components.RemoveSubscriberRequestParams, id: string, subscriberId: string) {
	return webapi.delete<components.Response>(`/api/admin/lists/${id}/subscribers/${subscriberId}`, params)
}

/**
 * @description 
 * @param params
 */
export function getSubscriberDetail(params: components.GetSubscriberDetailRequestParams, id: string, subscriberId: string) {
	return webapi.get<components.SubscriberDetailResponse>(`/api/admin/lists/${id}/subscribers/${subscriberId}`, params)
}

/**
 * @description 
 * @param params
 */
export function listCustomFields(params: components.ListCustomFieldsRequestParams, listId: string) {
	return webapi.get<components.ListCustomFieldsResponse>(`/api/admin/lists/${listId}/custom-fields`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function createCustomField(params: components.CreateCustomFieldRequestParams, req: components.CreateCustomFieldRequest, listId: string) {
	return webapi.post<components.CustomFieldInfo>(`/api/admin/lists/${listId}/custom-fields`, params, req)
}

/**
 * @description 
 * @param params
 */
export function getCustomField(params: components.GetCustomFieldRequestParams, listId: string, fieldId: string) {
	return webapi.get<components.CustomFieldInfo>(`/api/admin/lists/${listId}/custom-fields/${fieldId}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateCustomField(params: components.UpdateCustomFieldRequestParams, req: components.UpdateCustomFieldRequest, listId: string, fieldId: string) {
	return webapi.put<components.CustomFieldInfo>(`/api/admin/lists/${listId}/custom-fields/${fieldId}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteCustomField(params: components.DeleteCustomFieldRequestParams, listId: string, fieldId: string) {
	return webapi.delete<components.Response>(`/api/admin/lists/${listId}/custom-fields/${fieldId}`, params)
}

/**
 * @description 
 */
export function listOrganizations() {
	return webapi.get<components.OrgListResponse>(`/api/admin/organizations`)
}

/**
 * @description 
 * @param req
 */
export function createOrganization(req: components.CreateOrgRequest) {
	return webapi.post<components.OrgInfo>(`/api/admin/organizations`, req)
}

/**
 * @description 
 */
export function getAllOrganizationsStats() {
	return webapi.get<components.OrgBulkStatsResponse>(`/api/admin/organizations-stats`)
}

/**
 * @description 
 * @param params
 */
export function getOrganization(params: components.GetOrgRequestParams, id: string) {
	return webapi.get<components.OrgInfo>(`/api/admin/organizations/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateOrganization(params: components.UpdateOrgRequestParams, req: components.UpdateOrgRequest, id: string) {
	return webapi.put<components.OrgInfo>(`/api/admin/organizations/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteOrganization(params: components.DeleteOrgRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/organizations/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function getDashboardStats(params: components.GetDashboardStatsRequestParams, id: string) {
	return webapi.get<components.DashboardStatsResponse>(`/api/admin/organizations/${id}/dashboard-stats`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateOrgEmailSettings(params: components.UpdateOrgEmailSettingsRequestParams, req: components.UpdateOrgEmailSettingsRequest, id: string) {
	return webapi.put<components.OrgInfo>(`/api/admin/organizations/${id}/email`, params, req)
}

/**
 * @description "Invite a person to a brand. Outlet is invite-only: the invitation decides the brand and role."
 * @param params
 * @param req
 */
export function createInvitation(params: components.CreateInvitationRequestParams, req: components.CreateInvitationRequest, id: string) {
	return webapi.post<components.CreateInvitationResponse>(`/api/admin/organizations/${id}/invitations`, params, req)
}

/**
 * @description "A brand's people: its members with their roles, and invitations not yet accepted with when they expire (brand admins)"
 * @param params
 */
export function listOrgPeople(params: components.ListOrgPeopleRequestParams, id: string) {
	return webapi.get<components.ListOrgPeopleResponse>(`/api/admin/organizations/${id}/people`, params)
}

/**
 * @description 
 * @param params
 */
export function regenerateOrgApiKey(params: components.RegenerateApiKeyRequestParams, id: string) {
	return webapi.post<components.OrgInfo>(`/api/admin/organizations/${id}/regenerate-key`, params)
}

/**
 * @description 
 * @param params
 */
export function getOrganizationBySlug(params: components.GetOrgBySlugRequestParams, slug: string) {
	return webapi.get<components.OrgInfo>(`/api/admin/organizations/slug/${slug}`, params)
}

/**
 * @description 
 */
export function getOutboundOverview() {
	return webapi.get<components.OutboundOverview>(`/api/admin/outbound`)
}

/**
 * @description 
 * @param req
 */
export function createOutboundCampaign(req: components.OutboundCampaignRequest) {
	return webapi.post<components.OutboundCampaignResponse>(`/api/admin/outbound/campaigns`, req)
}

/**
 * @description 
 * @param params
 */
export function getOutboundCampaign(params: components.OutboundIDRequestParams, id: string) {
	return webapi.get<components.OutboundCampaignResults>(`/api/admin/outbound/campaigns/${id}`, params)
}

/**
 * @description 
 * @param req
 */
export function setOutboundDNSToken(req: components.OutboundDNSTokenRequest) {
	return webapi.put<components.Response>(`/api/admin/outbound/dns-token`, req)
}

/**
 * @description 
 */
export function getOutboundDoNotContact() {
	return webapi.get<components.OutboundDNC>(`/api/admin/outbound/do-not-contact`)
}

/**
 * @description 
 * @param req
 */
export function addOutboundDoNotContact(req: components.OutboundDNCAddRequest) {
	return webapi.post<components.OutboundDNCAddResponse>(`/api/admin/outbound/do-not-contact`, req)
}

/**
 * @description 
 * @param params
 */
export function deleteOutboundDoNotContactList(params: components.OutboundDNCDeleteRequestParams) {
	return webapi.delete<components.Response>(`/api/admin/outbound/do-not-contact`, params)
}

/**
 * @description 
 * @param params
 */
export function checkOutboundDoNotContact(params: components.OutboundDNCCheckRequestParams) {
	return webapi.get<components.OutboundDNCCheck>(`/api/admin/outbound/do-not-contact/check`, params)
}

/**
 * @description 
 * @param req
 */
export function updateOutboundDoNotContactSettings(req: components.OutboundDNCSettingsRequest) {
	return webapi.put<components.OutboundDNCSettings>(`/api/admin/outbound/do-not-contact/settings`, req)
}

/**
 * @description 
 * @param req
 */
export function addOutboundDomain(req: components.OutboundDomainRequest) {
	return webapi.post<components.OutboundDomainResponse>(`/api/admin/outbound/domains`, req)
}

/**
 * @description 
 * @param params
 */
export function checkOutboundDomain(params: components.OutboundIDRequestParams, id: string) {
	return webapi.post<components.OutboundDomainInfo>(`/api/admin/outbound/domains/${id}/check`, params)
}

/**
 * @description 
 * @param params
 */
export function listOutboundDrafts(params: components.OutboundListRequestParams) {
	return webapi.get<components.OutboundDraftList>(`/api/admin/outbound/drafts`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function editOutboundDraft(params: components.OutboundEditDraftRequestParams, req: components.OutboundEditDraftRequest, id: string) {
	return webapi.put<components.Response>(`/api/admin/outbound/drafts/${id}`, params, req)
}

/**
 * @description 
 * @param req
 */
export function reviewOutboundDrafts(req: components.OutboundReviewRequest) {
	return webapi.post<components.OutboundReviewResponse>(`/api/admin/outbound/drafts/review`, req)
}

/**
 * @description 
 * @param req
 */
export function setOutboundEnabled(req: components.OutboundEnabledRequest) {
	return webapi.put<components.Response>(`/api/admin/outbound/enabled`, req)
}

/**
 * @description 
 * @param params
 */
export function explainOutbound(params: components.OutboundExplainRequestParams) {
	return webapi.get<components.OutboundExplainResponse>(`/api/admin/outbound/explain`, params)
}

/**
 * @description 
 * @param req
 */
export function addOutboundMailboxes(req: components.OutboundAddMailboxesRequest) {
	return webapi.post<components.OutboundAddMailboxesResponse>(`/api/admin/outbound/mailboxes`, req)
}

/**
 * @description 
 * @param params
 */
export function listOutboundMaterials(params: components.OutboundMaterialListRequestParams) {
	return webapi.get<components.OutboundMaterialList>(`/api/admin/outbound/materials`, params)
}

/**
 * @description 
 * @param req
 */
export function createOutboundMaterial(req: components.OutboundMaterialRequest) {
	return webapi.post<components.OutboundMaterial>(`/api/admin/outbound/materials`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateOutboundMaterial(params: components.UpdateOutboundMaterialRequestParams, req: components.UpdateOutboundMaterialRequest, id: string) {
	return webapi.put<components.OutboundMaterial>(`/api/admin/outbound/materials/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteOutboundMaterial(params: components.OutboundMaterialIDRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/outbound/materials/${id}`, params)
}

/**
 * @description 
 */
export function getOutboundPace() {
	return webapi.get<components.OutboundPace>(`/api/admin/outbound/pace`)
}

/**
 * @description 
 * @param req
 */
export function setOutboundPace(req: components.OutboundPaceRequest) {
	return webapi.put<components.OutboundPace>(`/api/admin/outbound/pace`, req)
}

/**
 * @description 
 * @param req
 */
export function pauseOutbound(req: components.OutboundPauseRequest) {
	return webapi.post<components.Response>(`/api/admin/outbound/pause`, req)
}

/**
 * @description 
 */
export function getOutboundProfile() {
	return webapi.get<components.OutboundProfile>(`/api/admin/outbound/profile`)
}

/**
 * @description 
 * @param req
 */
export function updateOutboundProfile(req: components.OutboundProfile) {
	return webapi.put<components.OutboundProfile>(`/api/admin/outbound/profile`, req)
}

/**
 * @description 
 * @param params
 */
export function listOutboundProspects(params: components.OutboundListProspectsRequestParams) {
	return webapi.get<components.OutboundProspectList>(`/api/admin/outbound/prospects`, params)
}

/**
 * @description 
 * @param req
 */
export function addOutboundProspects(req: components.OutboundAddProspectsRequest) {
	return webapi.post<components.OutboundAddProspectsResponse>(`/api/admin/outbound/prospects`, req)
}

/**
 * @description 
 * @param params
 */
export function markOutboundPartner(params: components.OutboundIDRequestParams, id: string) {
	return webapi.post<components.Response>(`/api/admin/outbound/prospects/${id}/partner`, params)
}

/**
 * @description 
 * @param params
 */
export function listOutboundReplies(params: components.OutboundListRepliesRequestParams) {
	return webapi.get<components.OutboundReplyList>(`/api/admin/outbound/replies`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function answerOutboundReply(params: components.OutboundAnswerRequestParams, req: components.OutboundAnswerRequest, id: string) {
	return webapi.post<components.Response>(`/api/admin/outbound/replies/${id}/answer`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function classifyOutboundReply(params: components.OutboundClassifyRequestParams, req: components.OutboundClassifyRequest, id: string) {
	return webapi.post<components.Response>(`/api/admin/outbound/replies/${id}/classify`, params, req)
}

/**
 * @description 
 */
export function listOutboundSegments() {
	return webapi.get<components.OutboundSegmentList>(`/api/admin/outbound/segments`)
}

/**
 * @description 
 * @param req
 */
export function createOutboundSegment(req: components.OutboundSegmentRequest) {
	return webapi.post<components.OutboundSegment>(`/api/admin/outbound/segments`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateOutboundSegment(params: components.UpdateOutboundSegmentRequestParams, req: components.UpdateOutboundSegmentRequest, id: string) {
	return webapi.put<components.OutboundSegment>(`/api/admin/outbound/segments/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteOutboundSegment(params: components.OutboundIDRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/outbound/segments/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function addOutboundSegmentProspects(params: components.OutboundSegmentAddRequestParams, req: components.OutboundSegmentAddRequest, id: string) {
	return webapi.post<components.OutboundAddProspectsResponse>(`/api/admin/outbound/segments/${id}/prospects`, params, req)
}

/**
 * @description 
 * @param req
 */
export function updateOutboundSettings(req: components.OutboundSettingsRequest) {
	return webapi.put<components.Response>(`/api/admin/outbound/settings`, req)
}

/**
 * @description 
 * @param params
 */
export function listMailboxConnections(params: components.MailboxConnectionListRequestParams) {
	return webapi.get<components.MailboxConnectionList>(`/api/admin/outbound/connections`, params)
}

/**
 * @description 
 * @param req
 */
export function addMailboxConnection(req: components.MailboxConnectionRequest) {
	return webapi.post<components.MailboxConnection>(`/api/admin/outbound/connections`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateMailboxConnection(params: components.UpdateMailboxConnectionRequestParams, req: components.UpdateMailboxConnectionRequest, id: string) {
	return webapi.put<components.MailboxConnection>(`/api/admin/outbound/connections/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function removeMailboxConnection(params: components.MailboxConnectionIDRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/outbound/connections/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function buyMailboxService(params: components.MailboxServiceBuyRequestParams, req: components.MailboxServiceBuyRequest, id: string) {
	return webapi.post<components.MailboxServiceBuyResponse>(`/api/admin/outbound/connections/${id}/buy`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function connectMailboxServiceDomain(params: components.MailboxServiceConnectRequestParams, req: components.MailboxServiceConnectRequest, id: string) {
	return webapi.post<components.MailboxServiceDomainResponse>(`/api/admin/outbound/connections/${id}/domains`, params, req)
}

/**
 * @description 
 * @param params
 */
export function getMailboxServiceInventory(params: components.MailboxConnectionIDRequestParams, id: string) {
	return webapi.get<components.MailboxServiceInventory>(`/api/admin/outbound/connections/${id}/inventory`, params)
}

/**
 * @description 
 * @param params
 */
export function deleteMailboxServiceMailbox(params: components.MailboxServiceDeleteRequestParams, id: string, mailbox_id: string) {
	return webapi.delete<components.Response>(`/api/admin/outbound/connections/${id}/mailboxes/${mailbox_id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function quoteMailboxService(params: components.MailboxServiceQuoteRequestParams, req: components.MailboxServiceQuoteRequest, id: string) {
	return webapi.post<components.MailboxServiceQuote>(`/api/admin/outbound/connections/${id}/quotes`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function syncMailboxService(params: components.MailboxServiceSyncRequestParams, req: components.MailboxServiceSyncRequest, id: string) {
	return webapi.post<components.MailboxServiceSyncResponse>(`/api/admin/outbound/connections/${id}/sync`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function moveOutboundDomainConnection(params: components.MoveDomainConnectionRequestParams, req: components.MoveDomainConnectionRequest, id: string) {
	return webapi.put<components.MailboxConnection>(`/api/admin/outbound/domains/${id}/connection`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function moveSendingDomain(params: components.MoveDomainRequestParams, req: components.MoveDomainRequest, id: string) {
	return webapi.put<components.Response>(`/api/admin/sending/domains/${id}/pathway`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function setMailboxDailyLimit(params: components.MailboxDailyLimitRequestParams, req: components.MailboxDailyLimitRequest, id: string) {
	return webapi.put<components.Response>(`/api/admin/sending/mailboxes/${id}/daily-limit`, params, req)
}

/**
 * @description 
 */
export function listSendingPathways() {
	return webapi.get<components.SendingPathwayList>(`/api/admin/sending/pathways`)
}

/**
 * @description 
 * @param req
 */
export function createSendingPathway(req: components.SendingPathwayRequest) {
	return webapi.post<components.SendingPathway>(`/api/admin/sending/pathways`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateSendingPathway(params: components.UpdateSendingPathwayRequestParams, req: components.UpdateSendingPathwayRequest, id: string) {
	return webapi.put<components.SendingPathway>(`/api/admin/sending/pathways/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteSendingPathway(params: components.SendingPathwayIDRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/sending/pathways/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function listEmailQueue(params: components.EmailQueueListRequestParams) {
	return webapi.get<components.EmailQueueListResponse>(`/api/admin/email-queue`, params)
}

/**
 * @description 
 * @param params
 */
export function cancelEmail(params: components.CancelEmailRequestParams, id: string) {
	return webapi.post<components.Response>(`/api/admin/email-queue/${id}/cancel`, params)
}

/**
 * @description 
 * @param req
 */
export function createEntryRule(req: components.CreateEntryRuleRequest) {
	return webapi.post<components.EntryRuleResponse>(`/api/admin/entry-rules`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateEntryRule(params: components.UpdateEntryRuleRequestParams, req: components.UpdateEntryRuleRequest, id: string) {
	return webapi.put<components.EntryRuleResponse>(`/api/admin/entry-rules/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteEntryRule(params: components.DeleteEntryRuleRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/entry-rules/${id}`, params)
}

/**
 * @description 
 */
export function listSequences() {
	return webapi.get<components.SequenceListResponse>(`/api/admin/sequences`)
}

/**
 * @description 
 * @param req
 */
export function createSequence(req: components.CreateSequenceRequest) {
	return webapi.post<components.SequenceInfo>(`/api/admin/sequences`, req)
}

/**
 * @description 
 * @param params
 */
export function getSequence(params: components.GetSequenceRequestParams, id: string) {
	return webapi.get<components.SequenceDetailResponse>(`/api/admin/sequences/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateSequence(params: components.UpdateSequenceRequestParams, req: components.UpdateSequenceRequest, id: string) {
	return webapi.put<components.SequenceInfo>(`/api/admin/sequences/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteSequence(params: components.GetSequenceRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/sequences/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function getSequenceStats(params: components.SequenceStatsRequestParams, id: string) {
	return webapi.get<components.SequenceStatsResponse>(`/api/admin/sequences/${id}/stats`, params)
}

/**
 * @description "Enroll a contact of the brand in one of its sequences, as the signed-in member (the same enrollment as the SDK route)"
 * @param req
 */
export function adminEnrollInSequence(req: components.EnrollSequenceRequest) {
	return webapi.post<components.EnrollSequenceResponse>(`/api/admin/sequences/enroll`, req)
}

/**
 * @description 
 * @param req
 */
export function createTemplate(req: components.CreateTemplateRequest) {
	return webapi.post<components.TemplateInfo>(`/api/admin/templates`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateTemplate(params: components.UpdateTemplateRequestParams, req: components.UpdateTemplateRequest, id: string) {
	return webapi.put<components.TemplateInfo>(`/api/admin/templates/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteTemplate(params: components.DeleteTemplateRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/templates/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function listStepTranslations(params: components.ListTranslationsRequestParams, id: string) {
	return webapi.get<components.ListTranslationsResponse>(`/api/admin/templates/${id}/translations`, params)
}

/**
 * @description 
 * @param params
 */
export function getStepTranslation(params: components.TranslationRequestParams, id: string, language: string) {
	return webapi.get<components.TranslationInfo>(`/api/admin/templates/${id}/translations/${language}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function setStepTranslation(params: components.SetTranslationRequestParams, req: components.SetTranslationRequest, id: string, language: string) {
	return webapi.put<components.TranslationInfo>(`/api/admin/templates/${id}/translations/${language}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteStepTranslation(params: components.TranslationRequestParams, id: string, language: string) {
	return webapi.delete<components.Response>(`/api/admin/templates/${id}/translations/${language}`, params)
}

/**
 * @description 
 */
export function getPlatformSettings() {
	return webapi.get<components.GetPlatformSettingsResponse>(`/api/admin/settings`)
}

/**
 * @description 
 * @param params
 */
export function getPlatformSettingsByCategory(params: components.GetPlatformSettingsByCategoryRequestParams, category: string) {
	return webapi.get<components.GetPlatformSettingsResponse>(`/api/admin/settings/${category}`, params)
}

/**
 * @description 
 * @param req
 */
export function updateEmailSettings(req: components.UpdateEmailSettingsRequest) {
	return webapi.put<components.UpdateSettingsResponse>(`/api/admin/settings/email`, req)
}

/**
 * @description 
 */
export function getPlatformSESQuota() {
	return webapi.get<components.SESQuotaResponse>(`/api/admin/settings/ses-quota`)
}

/**
 * @description 
 */
export function getSetupStatus() {
	return webapi.get<components.SetupStatusResponse>(`/api/admin/settings/setup-status`)
}

/**
 * @description 
 * @param params
 */
export function blockSubscriber(params: components.SubscriberActionRequestParams, id: string) {
	return webapi.post<components.SubscriberInfo>(`/api/admin/subscribers/${id}/block`, params)
}

/**
 * @description 
 * @param params
 */
export function resubscribeSubscriber(params: components.SubscriberActionRequestParams, id: string) {
	return webapi.post<components.SubscriberInfo>(`/api/admin/subscribers/${id}/resubscribe`, params)
}

/**
 * @description 
 * @param params
 */
export function unblockSubscriber(params: components.SubscriberActionRequestParams, id: string) {
	return webapi.post<components.SubscriberInfo>(`/api/admin/subscribers/${id}/unblock`, params)
}

/**
 * @description 
 * @param params
 */
export function unsubscribeSubscriber(params: components.SubscriberActionRequestParams, id: string) {
	return webapi.post<components.SubscriberInfo>(`/api/admin/subscribers/${id}/unsubscribe`, params)
}

/**
 * @description 
 * @param params
 */
export function verifySubscriber(params: components.SubscriberActionRequestParams, id: string) {
	return webapi.post<components.SubscriberInfo>(`/api/admin/subscribers/${id}/verify`, params)
}

/**
 * @description 
 */
export function checkForUpdates() {
	return webapi.get<components.UpdateCheckResponse>(`/api/admin/system/updates/check`)
}

/**
 * @description 
 */
export function getVersion() {
	return webapi.get<components.VersionInfo>(`/api/admin/system/version`)
}

/**
 * @description 
 */
export function listTransactionalEmails() {
	return webapi.get<components.ListTransactionalEmailsResponse>(`/api/admin/transactional-emails`)
}

/**
 * @description 
 * @param req
 */
export function createTransactionalEmail(req: components.CreateTransactionalEmailRequest) {
	return webapi.post<components.TransactionalEmailInfo>(`/api/admin/transactional-emails`, req)
}

/**
 * @description 
 * @param params
 */
export function getTransactionalEmail(params: components.GetTransactionalEmailRequestParams, id: string) {
	return webapi.get<components.TransactionalEmailInfo>(`/api/admin/transactional-emails/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateTransactionalEmail(params: components.UpdateTransactionalEmailRequestParams, req: components.UpdateTransactionalEmailRequest, id: string) {
	return webapi.put<components.TransactionalEmailInfo>(`/api/admin/transactional-emails/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteTransactionalEmail(params: components.DeleteTransactionalEmailRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/transactional-emails/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function getTransactionalEmailStats(params: components.GetTransactionalEmailRequestParams, id: string) {
	return webapi.get<components.TransactionalStatsResponse>(`/api/admin/transactional-emails/${id}/stats`, params)
}

/**
 * @description 
 * @param params
 */
export function listTransactionalTranslations(params: components.ListTranslationsRequestParams, id: string) {
	return webapi.get<components.ListTranslationsResponse>(`/api/admin/transactional-emails/${id}/translations`, params)
}

/**
 * @description 
 * @param params
 */
export function getTransactionalTranslation(params: components.TranslationRequestParams, id: string, language: string) {
	return webapi.get<components.TranslationInfo>(`/api/admin/transactional-emails/${id}/translations/${language}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function setTransactionalTranslation(params: components.SetTranslationRequestParams, req: components.SetTranslationRequest, id: string, language: string) {
	return webapi.put<components.TranslationInfo>(`/api/admin/transactional-emails/${id}/translations/${language}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteTransactionalTranslation(params: components.TranslationRequestParams, id: string, language: string) {
	return webapi.delete<components.Response>(`/api/admin/transactional-emails/${id}/translations/${language}`, params)
}

/**
 * @description "Send a test transactional email as the signed-in member, through the same send as the SDK route"
 * @param req
 */
export function sendTransactionalTest(req: components.SendEmailRequest) {
	return webapi.post<components.SendEmailResponse>(`/api/admin/transactional-emails/test`, req)
}

/**
 * @description 
 */
export function listUsers() {
	return webapi.get<components.UserListResponse>(`/api/admin/users`)
}

/**
 * @description 
 * @param req
 */
export function createUser(req: components.CreateUserRequest) {
	return webapi.post<components.CreateUserResponse>(`/api/admin/users`, req)
}

/**
 * @description 
 * @param params
 */
export function getUser(params: components.GetUserRequestParams, id: string) {
	return webapi.get<components.UserInfo>(`/api/admin/users/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateUser(params: components.UpdateUserRequestParams, req: components.UpdateUserRequest, id: string) {
	return webapi.put<components.UserInfo>(`/api/admin/users/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteUser(params: components.DeleteUserRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/users/${id}`, params)
}

/**
 * @description 
 * @param req
 */
export function adminValidateEmail(req: components.ValidateEmailRequest) {
	return webapi.post<components.ValidationResult>(`/api/admin/validation/check`, req)
}

/**
 * @description 
 * @param req
 */
export function createValidationJob(req: components.CreateValidationJobRequest) {
	return webapi.post<components.ValidationJobInfo>(`/api/admin/validation/jobs`, req)
}

/**
 * @description 
 * @param params
 */
export function listValidationJobs(params: components.ListValidationJobsRequestParams) {
	return webapi.get<components.ListValidationJobsResponse>(`/api/admin/validation/jobs`, params)
}

/**
 * @description 
 * @param params
 */
export function getValidationJob(params: components.ValidationJobIdRequestParams, id: string) {
	return webapi.get<components.ValidationJobInfo>(`/api/admin/validation/jobs/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function applyValidationJob(params: components.ApplyValidationJobRequestParams, req: components.ApplyValidationJobRequest, id: string) {
	return webapi.post<components.ApplyValidationJobResponse>(`/api/admin/validation/jobs/${id}/apply`, params, req)
}

/**
 * @description 
 * @param params
 */
export function cancelValidationJob(params: components.ValidationJobIdRequestParams, id: string) {
	return webapi.post<components.ValidationJobInfo>(`/api/admin/validation/jobs/${id}/cancel`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function appendValidationJobEmails(params: components.AppendValidationJobEmailsRequestParams, req: components.AppendValidationJobEmailsRequest, id: string) {
	return webapi.post<components.ValidationJobInfo>(`/api/admin/validation/jobs/${id}/emails`, params, req)
}

/**
 * @description 
 * @param params
 */
export function listValidationResults(params: components.ListValidationResultsRequestParams, id: string) {
	return webapi.get<components.ListValidationResultsResponse>(`/api/admin/validation/jobs/${id}/results`, params)
}

/**
 * @description 
 * @param params
 */
export function startValidationJob(params: components.ValidationJobIdRequestParams, id: string) {
	return webapi.post<components.ValidationJobInfo>(`/api/admin/validation/jobs/${id}/start`, params)
}

/**
 * @description 
 * @param params
 */
export function getValidationUsage(params: components.ValidationUsageRequestParams) {
	return webapi.get<components.ValidationUsageResponse>(`/api/admin/validation/usage`, params)
}

/**
 * @description 
 */
export function adminListWebhooks() {
	return webapi.get<components.ListWebhooksResponse>(`/api/admin/webhooks`)
}

/**
 * @description 
 * @param req
 */
export function adminCreateWebhook(req: components.RegisterWebhookRequest) {
	return webapi.post<components.RegisterWebhookResponse>(`/api/admin/webhooks`, req)
}

/**
 * @description 
 * @param params
 */
export function adminGetWebhook(params: components.GetWebhookRequestParams, id: string) {
	return webapi.get<components.WebhookInfo>(`/api/admin/webhooks/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function adminUpdateWebhook(params: components.UpdateWebhookRequestParams, req: components.UpdateWebhookRequest, id: string) {
	return webapi.put<components.WebhookInfo>(`/api/admin/webhooks/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function adminDeleteWebhook(params: components.DeleteWebhookRequestParams, id: string) {
	return webapi.delete<components.Response>(`/api/admin/webhooks/${id}`, params)
}

/**
 * @description "A webhook's deliveries, newest first: status, tries and next retry"
 * @param params
 */
export function adminListWebhookDeliveries(params: components.ListWebhookDeliveriesRequestParams, id: string) {
	return webapi.get<components.ListWebhookDeliveriesResponse>(`/api/admin/webhooks/${id}/deliveries`, params)
}

/**
 * @description "Send a delivery again now, signed the same way"
 * @param params
 */
export function adminResendWebhookDelivery(params: components.ResendWebhookDeliveryRequestParams, id: string, delivery_id: string) {
	return webapi.post<components.ResendWebhookDeliveryResponse>(`/api/admin/webhooks/${id}/deliveries/${delivery_id}/resend`, params)
}

/**
 * @description 
 * @param params
 */
export function adminListWebhookLogs(params: components.ListWebhookLogsRequestParams, id: string) {
	return webapi.get<components.ListWebhookLogsResponse>(`/api/admin/webhooks/${id}/logs`, params)
}

/**
 * @description 
 * @param params
 */
export function adminTestWebhook(params: components.TestWebhookRequestParams, id: string) {
	return webapi.post<components.TestWebhookResponse>(`/api/admin/webhooks/${id}/test`, params)
}

/**
 * @description "Request password reset"
 * @param req
 */
export function forgotPassword(req: components.ForgotPasswordRequest) {
	return webapi.post<components.ForgotPasswordResponse>(`/api/v1/auth/forgot-password`, req)
}

/**
 * @description "User login"
 * @param req
 */
export function login(req: components.LoginRequest) {
	return webapi.post<components.LoginResponse>(`/api/v1/auth/login`, req)
}

/**
 * @description "Refresh access token using refresh token"
 * @param req
 */
export function refreshToken(req: components.RefreshTokenRequest) {
	return webapi.post<components.LoginResponse>(`/api/v1/auth/refresh`, req)
}

/**
 * @description "Create an account from an invitation (Outlet is invite-only)"
 * @param req
 */
export function register(req: components.RegisterRequest) {
	return webapi.post<components.RegisterResponse>(`/api/v1/auth/register`, req)
}

/**
 * @description "Reset password with token"
 * @param req
 */
export function resetPassword(req: components.ResetPasswordRequest) {
	return webapi.post<components.ResetPasswordResponse>(`/api/v1/auth/reset-password`, req)
}

/**
 * @description "Email a sign-in link and code (the same answer whether or not the address has an account)"
 * @param req
 */
export function sendSignInEmail(req: components.SendSignInEmailRequest) {
	return webapi.post<components.SendSignInEmailResponse>(`/api/v1/auth/sign-in-email`, req)
}

/**
 * @description "Sign in with the emailed link's token, or with the email and its code"
 * @param req
 */
export function signInWithEmail(req: components.SignInWithEmailRequest) {
	return webapi.post<components.LoginResponse>(`/api/v1/auth/sign-in-email/verify`, req)
}

/**
 * @description "Validate invitation token and get user details"
 * @param params
 */
export function validateInvitation(params: components.ValidateInvitationRequestParams) {
	return webapi.get<components.ValidateInvitationResponse>(`/api/v1/auth/validate-invitation`, params)
}

/**
 * @description "Verify email address"
 * @param params
 */
export function verifyEmail(params: components.VerifyEmailRequestParams) {
	return webapi.get<components.VerifyEmailResponse>(`/api/v1/auth/verify-email`, params)
}

/**
 * @description 
 * @param req
 */
export function networkLookup(req: components.NetworkLookupRequest) {
	return webapi.post<components.NetworkLookupResponse>(`/network/v1/lookup`, req)
}

/**
 * @description 
 * @param req
 */
export function networkReport(req: components.NetworkReportRequest) {
	return webapi.post<components.NetworkReportResponse>(`/network/v1/report`, req)
}

/**
 * @description 
 */
export function health() {
	return webapi.get<components.HealthResponse>(`/api/v1/health`)
}

/**
 * @description "Create initial admin account (only works when no admin exists)"
 * @param req
 */
export function createInitialAdmin(req: components.CreateInitialAdminRequest) {
	return webapi.post<components.CreateInitialAdminResponse>(`/api/v1/setup/admin`, req)
}

/**
 * @description "Check if initial setup is required"
 */
export function getPublicSetupStatus() {
	return webapi.get<components.SetupStatusResponse>(`/api/v1/setup/status`)
}

/**
 * @description 
 * @param req
 */
export function createContact(req: components.ContactRequest) {
	return webapi.post<components.ContactResponse>(`/sdk/v1/contacts`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function subscribeToList(params: components.SubscribeRequestParams, req: components.SubscribeRequest, slug: string) {
	return webapi.post<components.Response>(`/sdk/v1/lists/${slug}/subscribe`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function unsubscribeFromList(params: components.SubscribeRequestParams, req: components.SubscribeRequest, slug: string) {
	return webapi.post<components.Response>(`/sdk/v1/lists/${slug}/unsubscribe`, params, req)
}

/**
 * @description 
 * @param params
 */
export function getContact(params: components.GetContactRequestParams, id: string) {
	return webapi.get<components.SDKContactInfo>(`/sdk/v1/contacts/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateContact(params: components.UpdateContactRequestParams, req: components.UpdateContactRequest, id: string) {
	return webapi.put<components.SDKContactInfo>(`/sdk/v1/contacts/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function listContactActivity(params: components.ListContactActivityRequestParams, id: string) {
	return webapi.get<components.ListContactActivityResponse>(`/sdk/v1/contacts/${id}/activity`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function addContactTags(params: components.AddContactTagsRequestParams, req: components.AddContactTagsRequest, id: string) {
	return webapi.post<components.Response>(`/sdk/v1/contacts/${id}/tags`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function removeContactTags(params: components.RemoveContactTagsRequestParams, req: components.RemoveContactTagsRequest, id: string) {
	return webapi.delete<components.Response>(`/sdk/v1/contacts/${id}/tags`, params, req)
}

/**
 * @description 
 * @param req
 */
export function globalUnsubscribe(req: components.GlobalUnsubscribeRequest) {
	return webapi.post<components.Response>(`/sdk/v1/contacts/unsubscribe`, req)
}

/**
 * @description 
 * @param req
 */
export function sendEmail(req: components.SendEmailRequest) {
	return webapi.post<components.SendEmailResponse>(`/sdk/v1/emails`, req)
}

/**
 * @description 
 * @param params
 */
export function getEmailStatus(params: components.GetEmailStatusRequestParams, messageId: string) {
	return webapi.get<components.EmailStatusResponse>(`/sdk/v1/emails/${messageId}`, params)
}

/**
 * @description 
 * @param params
 */
export function listEmailEvents(params: components.ListEmailEventsRequestParams, messageId: string) {
	return webapi.get<components.ListEmailEventsResponse>(`/sdk/v1/emails/${messageId}/events`, params)
}

/**
 * @description 
 */
export function sdkOutboundOverview() {
	return webapi.get<components.OutboundOverview>(`/sdk/v1/outbound`)
}

/**
 * @description 
 * @param req
 */
export function sdkCreateOutboundCampaign(req: components.OutboundCampaignRequest) {
	return webapi.post<components.OutboundCampaignResponse>(`/sdk/v1/outbound/campaigns`, req)
}

/**
 * @description 
 * @param params
 */
export function sdkGetOutboundCampaign(params: components.OutboundIDRequestParams, id: string) {
	return webapi.get<components.OutboundCampaignResults>(`/sdk/v1/outbound/campaigns/${id}`, params)
}

/**
 * @description 
 * @param req
 */
export function sdkSetOutboundDNSToken(req: components.OutboundDNSTokenRequest) {
	return webapi.put<components.Response>(`/sdk/v1/outbound/dns-token`, req)
}

/**
 * @description 
 * @param req
 */
export function sdkAddOutboundDomain(req: components.OutboundDomainRequest) {
	return webapi.post<components.OutboundDomainResponse>(`/sdk/v1/outbound/domains`, req)
}

/**
 * @description 
 * @param params
 */
export function sdkCheckOutboundDomain(params: components.OutboundIDRequestParams, id: string) {
	return webapi.post<components.OutboundDomainInfo>(`/sdk/v1/outbound/domains/${id}/check`, params)
}

/**
 * @description 
 * @param params
 */
export function sdkListOutboundDrafts(params: components.OutboundListRequestParams) {
	return webapi.get<components.OutboundDraftList>(`/sdk/v1/outbound/drafts`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkEditOutboundDraft(params: components.OutboundEditDraftRequestParams, req: components.OutboundEditDraftRequest, id: string) {
	return webapi.put<components.Response>(`/sdk/v1/outbound/drafts/${id}`, params, req)
}

/**
 * @description 
 * @param req
 */
export function sdkReviewOutboundDrafts(req: components.OutboundReviewRequest) {
	return webapi.post<components.OutboundReviewResponse>(`/sdk/v1/outbound/drafts/review`, req)
}

/**
 * @description 
 * @param params
 */
export function sdkExplainOutbound(params: components.OutboundExplainRequestParams) {
	return webapi.get<components.OutboundExplainResponse>(`/sdk/v1/outbound/explain`, params)
}

/**
 * @description 
 * @param req
 */
export function sdkAddOutboundMailboxes(req: components.OutboundAddMailboxesRequest) {
	return webapi.post<components.OutboundAddMailboxesResponse>(`/sdk/v1/outbound/mailboxes`, req)
}

/**
 * @description 
 * @param req
 */
export function sdkPauseOutbound(req: components.OutboundPauseRequest) {
	return webapi.post<components.Response>(`/sdk/v1/outbound/pause`, req)
}

/**
 * @description 
 * @param params
 */
export function sdkListOutboundProspects(params: components.OutboundListProspectsRequestParams) {
	return webapi.get<components.OutboundProspectList>(`/sdk/v1/outbound/prospects`, params)
}

/**
 * @description 
 * @param req
 */
export function sdkAddOutboundProspects(req: components.OutboundAddProspectsRequest) {
	return webapi.post<components.OutboundAddProspectsResponse>(`/sdk/v1/outbound/prospects`, req)
}

/**
 * @description 
 * @param params
 */
export function sdkMarkOutboundPartner(params: components.OutboundIDRequestParams, id: string) {
	return webapi.post<components.Response>(`/sdk/v1/outbound/prospects/${id}/partner`, params)
}

/**
 * @description 
 * @param params
 */
export function sdkListOutboundReplies(params: components.OutboundListRepliesRequestParams) {
	return webapi.get<components.OutboundReplyList>(`/sdk/v1/outbound/replies`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkAnswerOutboundReply(params: components.OutboundAnswerRequestParams, req: components.OutboundAnswerRequest, id: string) {
	return webapi.post<components.Response>(`/sdk/v1/outbound/replies/${id}/answer`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkClassifyOutboundReply(params: components.OutboundClassifyRequestParams, req: components.OutboundClassifyRequest, id: string) {
	return webapi.post<components.Response>(`/sdk/v1/outbound/replies/${id}/classify`, params, req)
}

/**
 * @description 
 * @param req
 */
export function sdkUpdateOutboundSettings(req: components.OutboundSettingsRequest) {
	return webapi.put<components.Response>(`/sdk/v1/outbound/settings`, req)
}

/**
 * @description 
 * @param params
 */
export function sdkListMailboxConnections(params: components.MailboxConnectionListRequestParams) {
	return webapi.get<components.MailboxConnectionList>(`/sdk/v1/outbound/connections`, params)
}

/**
 * @description 
 * @param req
 */
export function sdkAddMailboxConnection(req: components.MailboxConnectionRequest) {
	return webapi.post<components.MailboxConnection>(`/sdk/v1/outbound/connections`, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkUpdateMailboxConnection(params: components.UpdateMailboxConnectionRequestParams, req: components.UpdateMailboxConnectionRequest, id: string) {
	return webapi.put<components.MailboxConnection>(`/sdk/v1/outbound/connections/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function sdkRemoveMailboxConnection(params: components.MailboxConnectionIDRequestParams, id: string) {
	return webapi.delete<components.Response>(`/sdk/v1/outbound/connections/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkBuyMailboxService(params: components.MailboxServiceBuyRequestParams, req: components.MailboxServiceBuyRequest, id: string) {
	return webapi.post<components.MailboxServiceBuyResponse>(`/sdk/v1/outbound/connections/${id}/buy`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkConnectMailboxServiceDomain(params: components.MailboxServiceConnectRequestParams, req: components.MailboxServiceConnectRequest, id: string) {
	return webapi.post<components.MailboxServiceDomainResponse>(`/sdk/v1/outbound/connections/${id}/domains`, params, req)
}

/**
 * @description 
 * @param params
 */
export function sdkGetMailboxServiceInventory(params: components.MailboxConnectionIDRequestParams, id: string) {
	return webapi.get<components.MailboxServiceInventory>(`/sdk/v1/outbound/connections/${id}/inventory`, params)
}

/**
 * @description 
 * @param params
 */
export function sdkDeleteMailboxServiceMailbox(params: components.MailboxServiceDeleteRequestParams, id: string, mailbox_id: string) {
	return webapi.delete<components.Response>(`/sdk/v1/outbound/connections/${id}/mailboxes/${mailbox_id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkQuoteMailboxService(params: components.MailboxServiceQuoteRequestParams, req: components.MailboxServiceQuoteRequest, id: string) {
	return webapi.post<components.MailboxServiceQuote>(`/sdk/v1/outbound/connections/${id}/quotes`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkSyncMailboxService(params: components.MailboxServiceSyncRequestParams, req: components.MailboxServiceSyncRequest, id: string) {
	return webapi.post<components.MailboxServiceSyncResponse>(`/sdk/v1/outbound/connections/${id}/sync`, params, req)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function sdkMoveOutboundDomainConnection(params: components.MoveDomainConnectionRequestParams, req: components.MoveDomainConnectionRequest, id: string) {
	return webapi.put<components.MailboxConnection>(`/sdk/v1/outbound/domains/${id}/connection`, params, req)
}

/**
 * @description 
 * @param req
 */
export function enrollInSequence(req: components.EnrollSequenceRequest) {
	return webapi.post<components.EnrollSequenceResponse>(`/sdk/v1/sequences/enroll`, req)
}

/**
 * @description 
 * @param params
 */
export function getSequenceEnrollments(params: components.GetSequenceEnrollmentRequestParams) {
	return webapi.get<components.ListSequenceEnrollmentsResponse>(`/sdk/v1/sequences/enrollments`, params)
}

/**
 * @description 
 * @param req
 */
export function pauseSequenceEnrollment(req: components.PauseSequenceRequest) {
	return webapi.post<components.Response>(`/sdk/v1/sequences/pause`, req)
}

/**
 * @description 
 * @param req
 */
export function resumeSequenceEnrollment(req: components.ResumeSequenceRequest) {
	return webapi.post<components.Response>(`/sdk/v1/sequences/resume`, req)
}

/**
 * @description 
 * @param req
 */
export function unenrollFromSequence(req: components.UnenrollSequenceRequest) {
	return webapi.post<components.Response>(`/sdk/v1/sequences/unenroll`, req)
}

/**
 * @description 
 * @param params
 */
export function getContactStats(params: components.GetContactStatsRequestParams) {
	return webapi.get<components.GetContactStatsResponse>(`/sdk/v1/stats/contacts`, params)
}

/**
 * @description 
 * @param params
 */
export function getEmailStats(params: components.GetEmailStatsRequestParams) {
	return webapi.get<components.GetEmailStatsResponse>(`/sdk/v1/stats/emails`, params)
}

/**
 * @description 
 * @param params
 */
export function getStatsOverview(params: components.GetStatsOverviewRequestParams) {
	return webapi.get<components.StatsOverviewResponse>(`/sdk/v1/stats/overview`, params)
}

/**
 * @description 
 * @param req
 */
export function trackClick(req: components.TrackClickRequest) {
	return webapi.post<components.Response>(`/sdk/v1/tracking/click`, req)
}

/**
 * @description 
 * @param req
 */
export function trackConfirm(req: components.TrackConfirmRequest) {
	return webapi.post<components.TrackConfirmResponse>(`/sdk/v1/tracking/confirm`, req)
}

/**
 * @description 
 * @param req
 */
export function trackOpen(req: components.TrackOpenRequest) {
	return webapi.post<components.Response>(`/sdk/v1/tracking/open`, req)
}

/**
 * @description 
 * @param req
 */
export function trackUnsubscribe(req: components.TrackUnsubscribeRequest) {
	return webapi.post<components.Response>(`/sdk/v1/tracking/unsubscribe`, req)
}

/**
 * @description 
 * @param req
 */
export function validateEmail(req: components.ValidateEmailRequest) {
	return webapi.post<components.ValidationResult>(`/sdk/v1/validate`, req)
}

/**
 * @description 
 * @param req
 */
export function validateBatch(req: components.ValidateBatchRequest) {
	return webapi.post<components.ValidationJobInfo>(`/sdk/v1/validate/batch`, req)
}

/**
 * @description 
 * @param params
 */
export function getValidateBatch(params: components.ValidationJobIdRequestParams, id: string) {
	return webapi.get<components.ValidateBatchResponse>(`/sdk/v1/validate/batch/${id}`, params)
}

/**
 * @description 
 * @param req
 */
export function registerWebhook(req: components.RegisterWebhookRequest) {
	return webapi.post<components.RegisterWebhookResponse>(`/sdk/v1/webhooks`, req)
}

/**
 * @description 
 */
export function listWebhooks() {
	return webapi.get<components.ListWebhooksResponse>(`/sdk/v1/webhooks`)
}

/**
 * @description 
 * @param params
 */
export function getWebhook(params: components.GetWebhookRequestParams, id: string) {
	return webapi.get<components.WebhookInfo>(`/sdk/v1/webhooks/${id}`, params)
}

/**
 * @description 
 * @param params
 * @param req
 */
export function updateWebhook(params: components.UpdateWebhookRequestParams, req: components.UpdateWebhookRequest, id: string) {
	return webapi.put<components.WebhookInfo>(`/sdk/v1/webhooks/${id}`, params, req)
}

/**
 * @description 
 * @param params
 */
export function deleteWebhook(params: components.DeleteWebhookRequestParams, id: string) {
	return webapi.delete<components.Response>(`/sdk/v1/webhooks/${id}`, params)
}

/**
 * @description 
 * @param params
 */
export function listWebhookLogs(params: components.ListWebhookLogsRequestParams, id: string) {
	return webapi.get<components.ListWebhookLogsResponse>(`/sdk/v1/webhooks/${id}/logs`, params)
}

/**
 * @description 
 * @param params
 */
export function testWebhook(params: components.TestWebhookRequestParams, id: string) {
	return webapi.post<components.TestWebhookResponse>(`/sdk/v1/webhooks/${id}/test`, params)
}
