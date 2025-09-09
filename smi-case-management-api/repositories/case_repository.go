package repositories

import (
	"context"
	"database/sql"
	"log"
	"smi-case-management-api/helpers"
	"smi-case-management-api/models"
	"smi-case-management-api/models/entities"
	"smi-case-management-api/models/requests"
)

type CaseRepository interface {
	ReadCaseById(ctx context.Context, db *sql.DB, caseId int) (entities.Case, error)
	ReadCases(ctx context.Context, tx *sql.Tx, caseEntity entities.Case) ([]entities.Case, error)
	ReadCasesDetailByCaseId(ctx context.Context, db *sql.DB, caseId int) ([]models.DTO, error)
	ReadPreAdmission(ctx context.Context, db *sql.DB, request models.DTO) (models.DTO, error)
	ReadPreAdmissionByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (entities.Case, error)
	PostPreAdmission(ctx context.Context, tx *sql.Tx, request requests.PostPreAdmission) (entities.Case, error)
	PutPreAdmission(ctx context.Context, tx *sql.Tx, caseId int, request requests.PutPreAdmission) (entities.Case, error)
	PatchPreDiagnose(ctx context.Context, db *sql.DB, caseEntity entities.Case) (bool, error)
	UpdateStatusApproval(ctx context.Context, db *sql.DB, caseEntity entities.Case) (bool, error)
	ReadCaseSummary(ctx context.Context, db *sql.DB, caseId int, beneficiaryId int) (*models.DTO_CaseSummary, error)
	ReadCurrentStatusCase(ctx context.Context, db *sql.DB, dto models.DTO, caseId int) ([]models.DTO, error)
	ReadBillingCaseInformationByCaseId(ctx context.Context, db *sql.DB, requestDTO models.DTO) ([]*models.DTO, error)
}

type CaseRepositoryImpl struct {
}

func NewCaseRepository() CaseRepository {
	return &CaseRepositoryImpl{}
}

func (repository *CaseRepositoryImpl) ReadCaseById(ctx context.Context, db *sql.DB, caseId int) (entities.Case, error) {

	query := `
						SELECT 
							[c].[id] as 'casesId', 
							[ms].Id as 'medicalServiceId', 
							[ms].[name] as 'medicalService', 
							[sm].[id] as 'subMedicalId', 
							[sm].[name] as 'subMedicalService', 
							[pm].[id] as 'planId', 
							[pm].[name] as 'plan', 
							[pm].[code] as 'codePlan', 
							[b].[id] as 'beneficiaryId', 
							[b].[member_name] as 'memberName', 
							[ct].[id] as 'claimTypeId', 
							[ct].[name] as 'claimType', 
							[st].[id] as 'statusId', 
							[st].[name] as 'status', 
							[c].[case_no], 
							[c].[admission_date], 
							[c].[discharge_date], 
							[c].[registration_date], 
							[c].[initial_diagnose_icd_id], 
							[icd1].[icd_code] as 'initialdiagnoseCode1', 
							[icd1].[icd_description] as 'initialdiagnoseDesc1', 
							[c].[initial_diagnose_icd_2_id], 
							[icd2].[icd_code] as 'initialdiagnoseCode2', 
							[icd2].[icd_description] as 'initialdiagnoseDesc2', 
							[c].[initial_diagnose_icd_3_id], 
							[icd3].[icd_code] as 'initialdiagnoseCode3', 
							[icd3].[icd_description] as 'initialdiagnoseDesc3', 
							[c].[initial_diagnose_icd_4_id], 
							[icd4].[icd_code] as 'initialdiagnoseCode4', 
							[icd4].[icd_description] as 'initialdiagnoseDesc4', 
							[c].[initial_diagnose_icd_5_id], 
							[icd5].[icd_code] as 'initialdiagnoseCode5', 
							[icd5].[icd_description] as 'initialdiagnoseDesc5', 
							[c].[initial_diagnose_date], 
							[c].[initial_diagnose_cause], 
							[c].[final_diagnose_icd_1_id], 
							[icd6].[icd_code] as 'finaldiagnoseCode1', 
							[icd6].[icd_description] as 'finaldiagnoseDesc1', 
							[c].[final_diagnose_icd_2_id], 
							[icd7].[icd_code] as 'finaldiagnoseCode2', 
							[icd7].[icd_description] as 'finaldiagnoseDesc2', 
							[c].[final_diagnose_icd_3_id], 
							[icd8].[icd_code] as 'finaldiagnoseCode3', 
							[icd8].[icd_description] as 'finaldiagnoseDesc3', 
							[c].[final_diagnose_icd_4_id], 
							[icd9].[icd_code] as 'finaldiagnoseCode4', 
							[icd9].[icd_description] as 'finaldiagnoseDesc4', 
							[c].[final_diagnose_icd_5_id], 
							[icd10].[icd_code] as 'finaldiagnoseCode5', 
							[icd10].[icd_description] as 'finaldiagnoseDesc5', 
							[c].[final_diagnose_cause], 
							[c].[remarks], 
							[c].[requestor_type_id], 
							[c].[path_beneficiary_signature], 
							[c].[path_beneficiary_photo], 
							[c].[path_beneficiary_id_card], 
							[c].[case_id], 
							[c].[beneficiary_plan_id], 
							[c].[create_by], 
							[c].[create_date], 
							[c].[update_by], 
							[c].[update_date], 
							[c].[isDeleted], 
							[c].[doctor_name], 
							[c].[reason], 
							[c].[link_case_id], 
							[c].[is_highPlan], 
							[c].[reason_claim_type_id] 
						FROM 
							[cases] [c] 
							JOIN [medical_service] [ms] ON [ms].[Id] = [c].[medical_service_id] 
							JOIN [sub_medical_service] [sm] ON [sm].[id] = [c].[sub_medical_service_id] 
							INNER JOIN beneficiary b ON b.id = c.beneficiary_id 
							LEFT JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id and bp.plan_id = c.plan_id --UPDATE
							LEFT JOIN plan_master pm ON pm.Id = bp.plan_id --AND b.id = bp.beneficiary_id
							INNER JOIN claim_type ct ON ct.id = c.claim_type_id 
							INNER JOIN status st ON st.id = c.case_status_id 
							LEFT JOIN icd icd1 ON icd1.id = c.initial_diagnose_icd_id 
							LEFT JOIN icd icd2 ON icd2.id = c.initial_diagnose_icd_2_id 
							LEFT JOIN icd icd3 ON icd3.id = c.initial_diagnose_icd_3_id 
							LEFT JOIN icd icd4 ON icd4.id = c.initial_diagnose_icd_4_id 
							LEFT JOIN icd icd5 ON icd5.id = c.initial_diagnose_icd_5_id 
							LEFT JOIN icd icd6 ON icd6.id = c.final_diagnose_icd_1_id 
							LEFT JOIN icd icd7 ON icd7.id = c.final_diagnose_icd_2_id 
							LEFT JOIN icd icd8 ON icd8.id = c.final_diagnose_icd_3_id 
							LEFT JOIN icd icd9 ON icd9.id = c.final_diagnose_icd_4_id 
							LEFT JOIN icd icd10 ON icd10.id = c.final_diagnose_icd_5_id 
						WHERE 
							[c].[isDeleted] = 0 
							AND [c].[id] = ? --70941
	`

	caseEntity := *entities.NewCase()

	log.Println("Query with params:", helpers.BindParams(query, []interface{}{caseId}))

	err := db.QueryRowContext(ctx, query, caseId).Scan(
		&caseEntity.Id,
		&caseEntity.MedicalService.Id,
		&caseEntity.MedicalService.Name,
		&caseEntity.SubMedicalService.Id,
		&caseEntity.SubMedicalService.Name,
		&caseEntity.PlanMaster.Id,
		&caseEntity.PlanMaster.Name,
		&caseEntity.PlanMaster.Code,
		&caseEntity.Beneficiary.Id,
		&caseEntity.Beneficiary.MemberName,
		&caseEntity.ClaimType.Id,
		&caseEntity.ClaimType.Name,
		&caseEntity.Status.Id,
		&caseEntity.Status.Name,
		&caseEntity.CaseNo,
		&caseEntity.AdmissionDate,
		&caseEntity.DischargeDate,
		&caseEntity.RegistrationDate,
		&caseEntity.InitialDiagnoseIcdId,
		&caseEntity.InitialDiagnoseIcd1.DiagnoseCode,
		&caseEntity.InitialDiagnoseIcd1.DiagnoseDesc,
		&caseEntity.InitialDiagnoseIcd2Id,
		&caseEntity.InitialDiagnoseIcd2.DiagnoseCode,
		&caseEntity.InitialDiagnoseIcd2.DiagnoseDesc,
		&caseEntity.InitialDiagnoseIcd3Id,
		&caseEntity.InitialDiagnoseIcd3.DiagnoseCode,
		&caseEntity.InitialDiagnoseIcd3.DiagnoseDesc,
		&caseEntity.InitialDiagnoseIcd4Id,
		&caseEntity.InitialDiagnoseIcd4.DiagnoseCode,
		&caseEntity.InitialDiagnoseIcd4.DiagnoseDesc,
		&caseEntity.InitialDiagnoseIcd5Id,
		&caseEntity.InitialDiagnoseIcd5.DiagnoseCode,
		&caseEntity.InitialDiagnoseIcd5.DiagnoseDesc,
		&caseEntity.InitialDiagnoseDate,
		&caseEntity.InitialDiagnoseCause,
		&caseEntity.FinalDiagnoseIcd1Id,
		&caseEntity.FinalDiagnoseIcd1.DiagnoseCode,
		&caseEntity.FinalDiagnoseIcd1.DiagnoseDesc,
		&caseEntity.FinalDiagnoseIcd2Id,
		&caseEntity.FinalDiagnoseIcd2.DiagnoseCode,
		&caseEntity.FinalDiagnoseIcd2.DiagnoseDesc,
		&caseEntity.FinalDiagnoseIcd3Id,
		&caseEntity.FinalDiagnoseIcd3.DiagnoseCode,
		&caseEntity.FinalDiagnoseIcd3.DiagnoseDesc,
		&caseEntity.FinalDiagnoseIcd4Id,
		&caseEntity.FinalDiagnoseIcd4.DiagnoseCode,
		&caseEntity.FinalDiagnoseIcd4.DiagnoseDesc,
		&caseEntity.FinalDiagnoseIcd5Id,
		&caseEntity.FinalDiagnoseIcd5.DiagnoseCode,
		&caseEntity.FinalDiagnoseIcd5.DiagnoseDesc,
		&caseEntity.FinalDiagnoseCause,
		&caseEntity.Remarks,
		&caseEntity.RequestorTypeId,
		&caseEntity.PathBeneficiarySignature,
		&caseEntity.PathBeneficiaryPhoto,
		&caseEntity.PathBeneficiaryIdCard,
		&caseEntity.CaseId,
		&caseEntity.BeneficiaryPlanId,
		&caseEntity.CreateBy,
		&caseEntity.CreateDate,
		&caseEntity.UpdateBy,
		&caseEntity.UpdateDate,
		&caseEntity.IsDeleted,
		&caseEntity.DoctorName,
		&caseEntity.Reason,
		&caseEntity.LinkCaseId,
		&caseEntity.IsHighPlan,
		&caseEntity.ReasonClaimTypeId,
	)

	if err != nil {
		return *entities.NewCase(), err
	}

	return caseEntity, nil
}

func (repository *CaseRepositoryImpl) ReadCases(ctx context.Context, tx *sql.Tx, caseEntity entities.Case) ([]entities.Case, error) {

	query := `
						SELECT 
						--TOP 100 -- TODO: Change to pagination
							c.id AS ID, 
							c.case_no AS CaseNo, 
							c.doctor_name DoctorName, 
							c.create_date AS RegistrationDate, 
							c.admission_date AS AdmissionDate, 
							c.discharge_date AS DischargeDate, 
							c.create_by AS CreateBy, 
							c.create_date AS CreateDate, 
							c.update_by UpdateBy, 
							c.update_date UpdateDate, 
							c.isDeleted IsDeleted, 

							b.id AS BeneficiaryID, 
							b.policy_id as PolicyID, 
							b.id AS MemberID, 
							b.member_name AS MemberName, 
							b.client_member_id AS ClientMemberID, 
							b.client_card_no AS CardNumber, 
							b.join_date JoinDate, 
							b.effective_date AS EffectiveDate, 
							b.experied_date AS ExpiredDate, 
							b.beneficiary_status_id as BeneficiaryStatus, 

							pay.Id AS PayerID, 
							pay.Payer_code AS PayerCode, 
							pay.payer_name AS PayerName, 

							corp.Id AS CorporateID, 
							corp.Corporate_Code AS CorporateCode, 
							corp.corporate_name AS CorporateName, 

							prov.id AS ProviderID, 
							prov.name AS Name, 
							prov.code AS Code, 

							ms.Id AS MedicalServiceID, 
							ms.name AS Name, 
							ms.Code AS Code, 

							sms.id AS SubMedicalServiceID, 
							sms.name AS Name, 
							sms.Code AS Code, 

							ct.id AS ClaimTypeID, 
							ct.name AS Name, 

							st.id AS StatusID, 
							st.name AS Name 
						FROM 
							cases c 
							JOIN beneficiary b ON c.beneficiary_id = b.id 
							JOIN policy pol ON b.policy_id = pol.id 
							JOIN corporate corp ON pol.corporate_id = corp.id 
							JOIN payer pay ON corp.payer_id = pay.id 
							JOIN provider prov ON c.provider_id = prov.id 
							JOIN medical_service ms ON c.medical_service_id = ms.id 
							JOIN sub_medical_service sms ON c.sub_medical_service_id = sms.id 
							JOIN status st ON c.case_status_id = st.Id 
							RIGHT JOIN Claim_type ct on ct.id = c.claim_type_id
						WHERE
							pay.Id = (CASE WHEN ? > 0 THEN ? ELSE pay.Id END)
							AND corp.Id = (CASE WHEN ? > 0 THEN ? ELSE  corp.Id END)
							AND prov.Id = (CASE WHEN ? > 0 THEN ? ELSE  prov.Id END)
							AND b.client_card_no = (CASE WHEN ? IS NOT NULL THEN ? ELSE b.client_card_no END)
							AND c.case_status_id = (CASE WHEN ? > 0 THEN ? ELSE c.case_status_id END)
							AND CAST(c.admission_date AS DATE) = COALESCE(NULLIF (?, null), CAST(c.admission_date AS DATE))
							AND c.isDeleted = 0
							AND b.client_member_id = (CASE WHEN ? IS NOT NULL THEN ? ELSE b.client_member_id END)
							AND ct.id = (CASE WHEN ? > 0 THEN ? ELSE ct.id END)
						ORDER BY c.id DESC
	`

	params := []interface{}{
		caseEntity.Payer.Id,                   // payer id
		caseEntity.Payer.Id,                   // payer id
		caseEntity.Corporate.Id,               // corporate id
		caseEntity.Corporate.Id,               // corporate id
		caseEntity.Provider.Id,                // provider id
		caseEntity.Provider.Id,                // provider id
		caseEntity.Beneficiary.ClientCardNo,   // card number
		caseEntity.Beneficiary.ClientCardNo,   // card number
		caseEntity.Status.Id,                  // status id
		caseEntity.Status.Id,                  // status id
		caseEntity.AdmissionDate,              // admission date
		caseEntity.Beneficiary.ClientMemberId, // client member id
		caseEntity.Beneficiary.ClientMemberId, // client member id
		caseEntity.ClaimType.Id,               // claim type id
		caseEntity.ClaimType.Id,               // claim type id
	}

	rows, err := tx.QueryContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	cases := make([]entities.Case, 0)

	for rows.Next() {
		caseEntity := *entities.NewCase()

		// err := rows.Scan(&caseEntity)

		err := rows.Scan(
			&caseEntity.Id,
			&caseEntity.CaseNo,
			&caseEntity.DoctorName,
			&caseEntity.RegistrationDate,
			&caseEntity.AdmissionDate,
			&caseEntity.DischargeDate,
			&caseEntity.CreateBy,
			&caseEntity.CreateDate,
			&caseEntity.UpdateBy,
			&caseEntity.UpdateDate,
			&caseEntity.IsDeleted,
			&caseEntity.Beneficiary.Id,
			&caseEntity.Beneficiary.PolicyId,
			&caseEntity.Beneficiary.MemberId,
			&caseEntity.Beneficiary.MemberName,
			&caseEntity.Beneficiary.ClientMemberId,
			&caseEntity.Beneficiary.ClientCardNo,
			&caseEntity.Beneficiary.JoinDate,
			&caseEntity.Beneficiary.EffectiveDate,
			&caseEntity.Beneficiary.ExpiredDate,
			&caseEntity.Beneficiary.BeneficiaryStatusId,
			&caseEntity.Payer.Id,
			&caseEntity.Payer.PayerCode,
			&caseEntity.Payer.PayerName,
			&caseEntity.Corporate.Id,
			&caseEntity.Corporate.CorporateCode,
			&caseEntity.Corporate.CorporateName,
			&caseEntity.Provider.Id,
			&caseEntity.Provider.Name,
			&caseEntity.Provider.Code,
			&caseEntity.MedicalService.Id,
			&caseEntity.MedicalService.Name,
			&caseEntity.MedicalService.Code,
			&caseEntity.SubMedicalService.Id,
			&caseEntity.SubMedicalService.Name,
			&caseEntity.SubMedicalService.Code,
			&caseEntity.ClaimType.Id,
			&caseEntity.ClaimType.Name,
			&caseEntity.Status.Id,
			&caseEntity.Status.Name,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		cases = append(cases, caseEntity)
	}

	return cases, nil
}

func (repository *CaseRepositoryImpl) ReadCasesDetailByCaseId(ctx context.Context, db *sql.DB, caseId int) ([]models.DTO, error) {

	query := `
						SELECT 
							[c].[id] as 'casesId', 
							-- b.id, 
							[c].[case_no] as 'caseNo', 
							[ms].Id as 'medicalServiceId', 
							[ms].[name] as 'medicalService', 
							[sm].[id] as 'subMedicalId', 
							[sm].[name] as 'subMedicalService', 
							[pm].[id] as 'planId', 
							[pm].[name] as 'plan', 
							[pm].[code] as 'codePlan', 
							[p].[id] as 'providerId', 
							[p].name as 'providerName', 
							--update
							[c].[admission_date] as 'admissionDate', 
							[b].[id] as 'beneficiaryId', 
							[b].[member_name] as 'memberName', 
							[b].[client_card_no] as 'cardNo', 
							[b].[employee_member_id] as 'memberId', 
							latest_ipol.id as 'indpolId', 
							latest_ipol.policy_no as 'indPolicyNo', 
							pol.Id as 'idPolicy', 
							pol.policy_no, 
							pol.policy_holder as 'policyHolder', 
							corp.Id as 'corporateId', 
							corp.corporate_name as 'corporateName', 
							pay.Id as 'payerId', 
							pay.payer_name as 'payerName' 
						FROM 
							[cases] [c] 
							JOIN [medical_service] [ms] ON [ms].[Id] = [c].[medical_service_id] 
							JOIN [sub_medical_service] [sm] ON [sm].[id] = [c].[sub_medical_service_id] 
							INNER JOIN beneficiary b ON b.id = c.beneficiary_id 
							INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id 
							and bp.plan_id = c.plan_id --UPDATE 
							OUTER APPLY (
								SELECT 
									TOP 1 * 
								FROM 
									ind_policy 
								WHERE 
									beneficiary_plan_id = bp.id 
								ORDER BY 
									ISNULL(end_date, '9999-12-31') DESC, 
									start_date DESC
							) latest_ipol 
							LEFT JOIN ind_policy ipol ON bp.id = ipol.beneficiary_plan_id 
							INNER JOIN policy pol ON b.policy_id = pol.Id 
							INNER JOIN plan_master pm ON pm.Id = bp.plan_id --AND b.id = bp.beneficiary_id
							INNER JOIN corporate corp ON pol.corporate_id = corp.Id 
							INNER JOIN payer pay ON corp.payer_id = pay.Id 
							LEFT JOIN provider p ON c.provider_id = p.id 
						WHERE 
							[c].[isDeleted] = 0 
							AND [c].[id] = ? --71232 --70941 caseid 161081
							`

	params := []interface{}{
		caseId,
	}

	log.Println(helpers.BindParams(query, params))

	rows, err := db.QueryContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}

	defer rows.Close()

	responses := make([]models.DTO, 0)

	for rows.Next() {
		response := *models.NewDTO()

		// err := rows.Scan(&caseEntity)

		err := rows.Scan(
			&response.Case.Id,
			&response.Case.CaseNo,
			&response.MedicalService.Id,
			&response.MedicalService.Name,
			&response.SubMedicalService.Id,
			&response.SubMedicalService.Name,
			&response.PlanMaster.Id,
			&response.PlanMaster.Name,
			&response.PlanMaster.Code,
			&response.Provider.Id,
			&response.Provider.Name,
			&response.Case.AdmissionDate,
			&response.Beneficiary.Id,
			&response.Beneficiary.MemberName,
			&response.Beneficiary.ClientCardNo,
			&response.Beneficiary.EmployeeMemberId,
			&response.IndPolicy.Id,
			&response.IndPolicy.PolicyNo,
			&response.Policy.Id,
			&response.Policy.PolicyNo,
			&response.Policy.PolicyHolder,
			&response.Corporate.Id,
			&response.Corporate.CorporateName,
			&response.Payer.Id,
			&response.Payer.PayerName,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		responses = append(responses, response)
	}

	return responses, nil
}

func (repository *CaseRepositoryImpl) PutPreAdmission(ctx context.Context, tx *sql.Tx, caseId int, request requests.PutPreAdmission) (entities.Case, error) {
	log.Println("Case Repository, PutPreAdmission")

	query := `
		UPDATE cases
		SET 
			medical_service_id = ?,
			sub_medical_service_id = ?,
			plan_id = ?,
			provider_id = ?,
			claim_type_id = ?,
			admission_date = ?,
			registration_date = ?,
			doctor_name = ?,
			remarks = ?,
			update_by = ?,
			update_date = ?
		WHERE id = ?
	`

	params := []interface{}{
		request.MedicalServiceId,
		request.SubMedicalServiceId,
		request.PlanId,
		request.ProviderId,
		request.ClaimTypeId,
		request.AdmissionDate,
		request.RegisterDate,
		request.DoctorName,
		request.Remarks,
		request.UpdatedBy,
		request.UpdatedDate,
		caseId,
	}

	log.Println("Query with params filled:", helpers.BindParams(query, params))

	_, err := tx.ExecContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return *entities.NewCase(), err
	}

	return *entities.NewCase(), nil
}

func (repository *CaseRepositoryImpl) PostPreAdmission(ctx context.Context, tx *sql.Tx, request requests.PostPreAdmission) (entities.Case, error) {
	log.Println("Case Repository, PostPreAdmission")

	// before: Gunakan OUTPUT Inserted.id untuk mengambil ID yang baru saja di-insert
	// after: Gunakan INSERT biasa, lalu SELECT SCOPE_IDENTITY() untuk ambil ID terbaru
	query := `
			INSERT INTO cases (
				medical_service_id,
				sub_medical_service_id,
				plan_id,
				provider_id,
				beneficiary_id,
				claim_type_id,
				case_status_id,
				case_no,
				admission_date,
				registration_date,
				remarks,
				requestor_type_id,
				case_id,
				create_by,
				create_date,
				isDeleted,
				doctor_name,
				beneficiary_plan_id
			)
			-- OUTPUT Inserted.id
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

			SELECT CAST(SCOPE_IDENTITY() AS INT);
		`

	params := []interface{}{
		request.MedicalServiceId,
		request.SubMedicalServiceId,
		request.PlanId,
		request.ProviderId,
		request.BeneficiaryId,
		request.ClaimTypeId,
		request.CaseStatusId,
		request.CaseNo,
		request.AdmissionDate,
		request.RegistrationDate,
		request.Remarks,
		request.RequestorTypeId,
		request.CaseId,
		request.CreatedBy,
		request.CreatedDate,
		request.IsDeleted,
		request.DoctorName,
		request.BeneficiaryPlanId,
	}

	// Hanya perlu satu langkah QueryRowContext + Scan untuk mendapatkan id
	// log.Println("Insert query with OUTPUT Inserted.id, params:", helpers.BindParams(query, params))
	log.Println("Insert query with SCOPE_IDENTITY(), params:", helpers.BindParams(query, params))

	var lastId int
	err := tx.QueryRowContext(ctx, query, params...).Scan(&lastId)
	if err != nil {
		// log.Println("Error inserting with OUTPUT Inserted.id:", err)
		log.Println("Error inserting case and getting ID via SCOPE_IDENTITY():", err)
		return entities.Case{}, err
	}

	// Buat struct Case baru dengan id hasil insert
	newCase := *entities.NewCase()
	newCase.Id = lastId

	return newCase, nil
}

func (repository *CaseRepositoryImpl) ReadPreAdmission(ctx context.Context, db *sql.DB, request models.DTO) (models.DTO, error) {
	// Mulai transaksi
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Println("Error starting transaction:", err)
		return models.DTO{}, err
	}
	defer tx.Rollback() // Rollback otomatis jika terjadi error sebelum commit

	// Query yang persis sama seperti yang diberikan
	query := `
						BEGIN TRANSACTION;
							-- GET ACTIVITY
							SELECT
								a.id AS 'Id',
								a.case_id AS 'CaseId',
								a.activity_process AS 'ActivityProcess',
								acm.id AS 'ActivityCategoryId',
								acm.name AS 'ActivityCategoryName',
								asm.id AS 'ActivitySubjectId',
								asm.name AS 'ActivitySubjectName',
								s.id AS 'ActivityStatusI',
								s.name AS 'ActivityStatusName',
								s.code AS 'ActivityStatusCode',
								s.group_name AS 'ActivityStatusGroupName',
								s.status_desc AS 'ActivityStatusDesc',
								a.notes AS 'Notes',
								a.open_date AS 'OpenDate',
								a.open_user AS 'OpenUser',
								a.inprogress_date AS 'InProgressDate',
								a.inprogress_user AS 'InProgressUser',
								a.done_date AS 'DoneDate',
								a.done_user AS 'DoneUser',
								a.created_date AS 'CreatedDate',
								a.created_by AS 'CreatedBy',
								(
									SELECT
										COUNT(*)
									FROM
										activity_remark
									WHERE
										activity_id = a.id
								) AS 'RemarkCount'
							FROM
								activity a
								JOIN activity_category_master acm ON a.activity_category_id = acm.id
								JOIN activity_subject_master asm ON a.activity_subject_id = asm.id
								JOIN status s ON a.activity_status_id = s.id
							WHERE
								a.case_id = ?
								-- AND s.id = @statusId

							-- MEMBER INFORMATION
							SELECT
								DISTINCT b.id,
								b.member_name AS 'patientName',
								b.birthdate AS 'birthDate',
								b.client_card_no AS 'cardNumber',
								b.client_member_id AS 'memberId',
								bp.id AS 'beneficiaryPlanId',
								bp.plan_id,
								ipol.id,
								ipol.policy_no AS 'indPolicyNo',
								b.join_date AS 'joinDate',
								b.experied_date AS 'expiredDate',
								pol.Id AS 'idPolicy',
								pol.policy_no AS 'policyHolder',
								corp.Id AS 'corporateId',
								corp.corporate_name AS 'corporateName',
								pay.Id AS 'payerId',
								pay.payer_name AS 'payerName'
							FROM
								beneficiary b
								INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id
								LEFT JOIN ind_policy ipol ON bp.id = ipol.beneficiary_plan_id
								INNER JOIN policy pol ON b.policy_id = pol.Id
								INNER JOIN corporate corp ON pol.corporate_id = corp.Id
								INNER JOIN payer pay ON corp.payer_id = pay.Id
							WHERE
								b.id = ?; -- 33350

							-- CASES ADMISSION / PRE ADMISSION AND STATUS ---QUERY GET CASES
							SELECT
								[c].[id] as 'casesId',
								[ms].Id as 'medicalServiceId',
								[ms].[name] as 'medicalService',
								[sm].[id] as 'subMedicalId',
								[sm].[name] as 'subMedicalService',
								[pm].[id] as 'planId',
								[pm].[name] as 'plan',
								[pm].[code] as 'codePlan',
								[p].[id] as 'providerId',
								[p].name as 'providerName',
								[b].[id] as 'beneficiaryId',
								[b].[member_name] as 'memberName',
								[ct].[id] as 'claimTypeId',
								[ct].[name] as 'claimType',
								[st].[id] as 'statusId',
								[st].[name] as 'status',
								[c].[case_no],
								[c].[admission_date],
								[c].[discharge_date],
								[c].[registration_date],
								[c].[initial_diagnose_icd_id],
								[icd1].[icd_code] as 'initialdiagnoseCode1',
								[icd1].[icd_description] as 'initialdiagnoseDesc1',
								[c].[initial_diagnose_icd_2_id],
								[icd2].[icd_code] as 'initialdiagnoseCode2',
								[icd2].[icd_description] as 'initialdiagnoseDesc2',
								[c].[initial_diagnose_icd_3_id],
								[icd3].[icd_code] as 'initialdiagnoseCode3',
								[icd3].[icd_description] as 'initialdiagnoseDesc3',
								[c].[initial_diagnose_icd_4_id],
								[icd4].[icd_code] as 'initialdiagnoseCode4',
								[icd4].[icd_description] as 'initialdiagnoseDesc4',
								[c].[initial_diagnose_icd_5_id],
								[icd5].[icd_code] as 'initialdiagnoseCode5',
								[icd5].[icd_description] as 'initialdiagnoseDesc5',
								[c].[initial_diagnose_date],
								[c].[initial_diagnose_cause],
								[c].[final_diagnose_icd_1_id],
								[icd6].[icd_code] as 'finaldiagnoseCode1',
								[icd6].[icd_description] as 'finaldiagnoseDesc1',
								[c].[final_diagnose_icd_2_id],
								[icd7].[icd_code] as 'finaldiagnoseCode2',
								[icd7].[icd_description] as 'finaldiagnoseDesc2',
								[c].[final_diagnose_icd_3_id],
								[icd8].[icd_code] as 'finaldiagnoseCode3',
								[icd8].[icd_description] as 'finaldiagnoseDesc3',
								[c].[final_diagnose_icd_4_id],
								[icd9].[icd_code] as 'finaldiagnoseCode4',
								[icd9].[icd_description] as 'finaldiagnoseDesc4',
								[c].[final_diagnose_icd_5_id],
								[icd10].[icd_code] as 'finaldiagnoseCode5',
								[icd10].[icd_description] as 'finaldiagnoseDesc5',
								[c].[final_diagnose_cause],
								[c].[remarks],
								[c].[requestor_type_id],
								[c].[path_beneficiary_signature],
								[c].[path_beneficiary_photo],
								[c].[path_beneficiary_id_card],
								[c].[case_id],
								[c].[beneficiary_plan_id],
								[c].[create_by],
								[c].[create_date],
								[c].[update_by],
								[c].[update_date],
								[c].[isDeleted],
								[c].[doctor_name],
								[c].[reason],
								[c].[link_case_id],
								[c].[is_highPlan],
								[c].[reason_claim_type_id]
							FROM
								[cases] [c]
								JOIN [medical_service] [ms] ON [ms].[Id] = [c].[medical_service_id]
								JOIN [sub_medical_service] [sm] ON [sm].[id] = [c].[sub_medical_service_id]
								INNER JOIN beneficiary b ON b.id = c.beneficiary_id
								INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id
								and bp.plan_id = c.plan_id --UPDATE
								INNER JOIN plan_master pm ON pm.Id = bp.plan_id --AND b.id = bp.beneficiary_id
								INNER JOIN claim_type ct ON ct.id = c.claim_type_id
								INNER JOIN status st ON st.id = c.case_status_id
								LEFT JOIN icd icd1 ON icd1.id = c.initial_diagnose_icd_id
								LEFT JOIN icd icd2 ON icd2.id = c.initial_diagnose_icd_2_id
								LEFT JOIN icd icd3 ON icd3.id = c.initial_diagnose_icd_3_id
								LEFT JOIN icd icd4 ON icd4.id = c.initial_diagnose_icd_4_id
								LEFT JOIN icd icd5 ON icd5.id = c.initial_diagnose_icd_5_id
								LEFT JOIN icd icd6 ON icd6.id = c.final_diagnose_icd_1_id
								LEFT JOIN icd icd7 ON icd7.id = c.final_diagnose_icd_2_id
								LEFT JOIN icd icd8 ON icd8.id = c.final_diagnose_icd_3_id
								LEFT JOIN icd icd9 ON icd9.id = c.final_diagnose_icd_4_id
								LEFT JOIN icd icd10 ON icd10.id = c.final_diagnose_icd_5_id
								LEFT JOIN provider p ON c.provider_id = p.id
								LEFT JOIN ind_policy ipol ON bp.id = ipol.beneficiary_plan_id and ipol.beneficiary_plan_id = c.plan_id
								INNER JOIN policy pol ON b.policy_id = pol.Id  
								INNER JOIN corporate corp ON pol.corporate_id = corp.Id
								INNER JOIN payer pay ON corp.payer_id = pay.Id
							WHERE
								[c].[isDeleted] = 0
								AND [c].[id] = ? --@Id --70941

							-- DOCUMENT CHECKLIST
							SELECT
								DISTINCT c.id AS 'caseId',
								adc.id AS 'idDocChecklist',
								adc.is_marked AS 'isMarked',
								dsm.id AS 'idSection',
								dsm.name AS 'sectionProcess',
								dcm.id AS 'idCategory',
								dcm.name AS 'categoryDocument',
								dtm.id AS 'idType',
								dtm.name AS 'documentType',
								ac.id AS 'idActivity',
								ac.activity_status_id AS 'idActivityStatus',
								stat.name AS 'statusActivity',
								adc.created_by AS 'createdBy',
								adc.created_date AS 'createdDate',
								adc.marked_by AS 'markedBy',
								adc.marked_date AS 'markedDate'
							FROM
								activity_doc_checklist adc
								INNER JOIN activity ac ON ac.id = adc.activity_id
								INNER JOIN cases c ON c.id = ac.case_id
								INNER JOIN doc_section_master dsm ON dsm.id = adc.doc_section_id
								INNER JOIN doc_category_master dcm ON dcm.id = adc.doc_category_id
								INNER JOIN doc_type_master dtm ON dtm.id = adc.doc_type_id
								INNER JOIN status stat ON stat.id = ac.activity_status_id
							WHERE
								ac.case_id = ? --@id;

							--ASESSMENT
							-- MONITORING & ASSESMMENT
							SELECT
								cm.id 'caseMonitoringId',
								cm.case_id 'caseId',
								cm.symptom,
								cm.symptom_date,
								cm.symptom_time,
								cm.temperature,
								cm.pulse,
								cm.respiratory,
								cm.pressure_sis,
								cm.pressure_dis,
								cm.therapy_plan,
								cm.monitoring_category_id,
								mc.name as [category],
								cm.monitoring_date,
								cm.monitoring_time,
								cm.monitoring_note,
								cm.create_by,
								cm.create_date,
								cm.update_by,
								cm.update_date,
								cm.isDeleted,
								cm.generalCondition,
								cm.hospitalizeIndication,
								cm.cause,
								ca.id,
								ca.room_type_id,
								rt.name as [roomType],
								ca.room_class_id,
								rc.name as [roomClass],
								ca.medic_no,
								ca.room_no,
								ca.procedures,
								ca.practitioner_name,
								ca.room_price,
								ca.create_by,
								ca.create_date,
								ca.update_by,
								ca.update_date,
								ca.isDeleted
							FROM
								case_monitoring cm
								JOIN cases c ON c.id = cm.case_id
								JOIN monitoring_category mc ON cm.monitoring_category_id = mc.id
								LEFT JOIN case_assessment ca ON cm.id = ca.case_monitoring_id
								LEFT JOIN room_type rt ON ca.room_type_id = rt.id
								LEFT JOIN room_class rc ON ca.room_class_id = rc.id
							WHERE
								cm.case_id = ? --@id ---caseid

							--RELATED CONDITON
							--SELECT*FROM related_condition
							SELECT
								crc.id,
								crc.case_id,
								crc.related_condition_id,
								rc.name,
								crc.create_by,
								crc.create_date,
								crc.update_by,
								crc.update_date,
								crc.isDeleted
							FROM
								case_related_condition crc
								LEFT JOIN related_condition rc ON crc.related_condition_id = rc.id
								JOIN cases c ON c.id = crc.case_id
							WHERE
								crc.case_id = ? --@Id --caseid
						COMMIT TRANSACTION;
	`

	params := []interface{}{
		request.Case.Id,
		request.Beneficiary.Id,
		request.Case.Id,
		request.Case.Id,
		request.Case.Id,
		request.Case.Id,
	}

	log.Println("Query with params:", helpers.BindParams(query, params))

	// Eksekusi query dalam transaksi
	rows, err := tx.QueryContext(ctx, query, params...)
	if err != nil {
		log.Println("Error executing query:", err)
		return models.DTO{}, err
	}
	defer rows.Close()

	// Inisialisasi DTO
	response := *models.NewDTO()

	// **1. Membaca hasil pertama (Activity)**
	var activities []entities.Activity
	for rows.Next() {
		var activity entities.Activity
		err := rows.Scan(
			&activity.Id,
			&activity.CaseId,
			&activity.ActivityProcess,
			&activity.ActivityCategory.Id,
			&activity.ActivityCategory.Name,
			&activity.ActivitySubject.Id,
			&activity.ActivitySubject.Name,
			&activity.Status.Id,
			&activity.Status.Name,
			&activity.Status.Code,
			&activity.Status.GroupName,
			&activity.Status.StatusDesc,
			&activity.Notes,
			&activity.OpenDate,
			&activity.OpenUser,
			&activity.InProgressDate,
			&activity.InProgressUser,
			&activity.DoneDate,
			&activity.DoneUser,
			&activity.CreatedDate,
			&activity.CreatedBy,
			&activity.RemarkCount,
		)
		if err != nil {
			return models.DTO{}, err
		}
		activities = append(activities, activity)
	}
	response.Activities = activities

	// **2. Pindah ke hasil query berikutnya (Beneficiary)**
	if !rows.NextResultSet() {
		return response, nil
	}
	var beneficiaries []entities.Beneficiary
	for rows.Next() {
		var beneficiary entities.Beneficiary
		err := rows.Scan(
			&beneficiary.Id,
			&beneficiary.MemberName,
			&beneficiary.Birthdate,
			&beneficiary.ClientCardNo,
			&beneficiary.ClientMemberId,
			&beneficiary.BeneficiaryPlan.Id,
			&beneficiary.BeneficiaryPlan.PlanId,
			&beneficiary.IndPolicy.Id,
			&beneficiary.IndPolicy.PolicyNo,
			&beneficiary.JoinDate,
			&beneficiary.ExpiredDate,
			&beneficiary.Policy.Id,
			&beneficiary.Policy.PolicyNo,
			&beneficiary.Corporate.Id,
			&beneficiary.Corporate.CorporateName,
			&beneficiary.Payer.Id,
			&beneficiary.Payer.PayerName,
		)
		if err != nil {
			return models.DTO{}, err
		}
		beneficiaries = append(beneficiaries, beneficiary)
	}
	response.Beneficiaries = beneficiaries

	// **3. Pindah ke hasil query berikutnya (Cases)**
	if !rows.NextResultSet() {
		return response, nil
	}
	var cases []entities.Case
	for rows.Next() {
		var caseData entities.Case
		err := rows.Scan(
			&caseData.Id,
			&caseData.MedicalService.Id,
			&caseData.MedicalService.Name,
			&caseData.SubMedicalService.Id,
			&caseData.SubMedicalService.Name,
			&caseData.PlanMaster.Id,
			&caseData.PlanMaster.Name,
			&caseData.PlanMaster.Code,
			&caseData.Provider.Id,
			&caseData.Provider.Name,
			&caseData.Beneficiary.Id,
			&caseData.Beneficiary.MemberName,
			&caseData.ClaimType.Id,
			&caseData.ClaimType.Name,
			&caseData.Status.Id,
			&caseData.Status.Name,
			&caseData.CaseNo,
			&caseData.AdmissionDate,
			&caseData.DischargeDate,
			&caseData.RegistrationDate,
			&caseData.InitialDiagnoseIcdId,
			&caseData.InitialDiagnoseIcd1.DiagnoseCode,
			&caseData.InitialDiagnoseIcd1.DiagnoseDesc,
			&caseData.InitialDiagnoseIcd2Id,
			&caseData.InitialDiagnoseIcd2.DiagnoseCode,
			&caseData.InitialDiagnoseIcd2.DiagnoseDesc,
			&caseData.InitialDiagnoseIcd3Id,
			&caseData.InitialDiagnoseIcd3.DiagnoseCode,
			&caseData.InitialDiagnoseIcd3.DiagnoseDesc,
			&caseData.InitialDiagnoseIcd4Id,
			&caseData.InitialDiagnoseIcd4.DiagnoseCode,
			&caseData.InitialDiagnoseIcd4.DiagnoseDesc,
			&caseData.InitialDiagnoseIcd5Id,
			&caseData.InitialDiagnoseIcd5.DiagnoseCode,
			&caseData.InitialDiagnoseIcd5.DiagnoseDesc,
			&caseData.InitialDiagnoseDate,
			&caseData.InitialDiagnoseCause,
			&caseData.FinalDiagnoseIcd1Id,
			&caseData.FinalDiagnoseIcd1.DiagnoseCode,
			&caseData.FinalDiagnoseIcd1.DiagnoseDesc,
			&caseData.FinalDiagnoseIcd2Id,
			&caseData.FinalDiagnoseIcd2.DiagnoseCode,
			&caseData.FinalDiagnoseIcd2.DiagnoseDesc,
			&caseData.FinalDiagnoseIcd3Id,
			&caseData.FinalDiagnoseIcd3.DiagnoseCode,
			&caseData.FinalDiagnoseIcd3.DiagnoseDesc,
			&caseData.FinalDiagnoseIcd4Id,
			&caseData.FinalDiagnoseIcd4.DiagnoseCode,
			&caseData.FinalDiagnoseIcd4.DiagnoseDesc,
			&caseData.FinalDiagnoseIcd5Id,
			&caseData.FinalDiagnoseIcd5.DiagnoseCode,
			&caseData.FinalDiagnoseIcd5.DiagnoseDesc,
			&caseData.FinalDiagnoseCause,
			&caseData.Remarks,
			&caseData.RequestorTypeId,
			&caseData.PathBeneficiarySignature,
			&caseData.PathBeneficiaryPhoto,
			&caseData.PathBeneficiaryIdCard,
			&caseData.CaseId,
			&caseData.BeneficiaryPlanId,
			&caseData.CreateBy,
			&caseData.CreateDate,
			&caseData.UpdateBy,
			&caseData.UpdateDate,
			&caseData.IsDeleted,
			&caseData.DoctorName,
			&caseData.Reason,
			&caseData.LinkCaseId,
			&caseData.IsHighPlan,
			&caseData.ReasonClaimTypeId,
		)
		if err != nil {
			return models.DTO{}, err
		}
		cases = append(cases, caseData)
	}
	response.Cases = cases

	// **4. Pindah ke hasil query berikutnya (Document Checklist)**
	if !rows.NextResultSet() {
		return response, nil
	}
	var activityDocChecklists []entities.ActivityDocChecklist
	for rows.Next() {
		var activityDocChecklist entities.ActivityDocChecklist
		err := rows.Scan(
			&activityDocChecklist.Case.Id,
			&activityDocChecklist.Id,
			&activityDocChecklist.IsMarked,
			&activityDocChecklist.DocSection.Id,
			&activityDocChecklist.DocSection.Name,
			&activityDocChecklist.DocCategory.Id,
			&activityDocChecklist.DocCategory.Name,
			&activityDocChecklist.DocType.Id,
			&activityDocChecklist.DocType.Name,
			&activityDocChecklist.Activity.Id,
			&activityDocChecklist.Activity.ActivityStatusId,
			&activityDocChecklist.Status.Name,
			&activityDocChecklist.CreatedBy,
			&activityDocChecklist.CreatedDate,
			&activityDocChecklist.MarkedBy,
			&activityDocChecklist.MarkedDate,
		)
		if err != nil {
			return models.DTO{}, err
		}
		activityDocChecklists = append(activityDocChecklists, activityDocChecklist)
	}
	response.ActivityDocChecklists = activityDocChecklists

	// **5. Pindah ke hasil query berikutnya (Monitoring & Assessment)**
	if !rows.NextResultSet() {
		return response, nil
	}
	var caseMonitorings []entities.CaseMonitoring
	for rows.Next() {
		var caseMonitoring entities.CaseMonitoring
		err := rows.Scan(
			&caseMonitoring.Id,
			&caseMonitoring.CaseId,
			&caseMonitoring.Symptom,
			&caseMonitoring.SymptomDate,
			&caseMonitoring.SymptomTime,
			&caseMonitoring.Temperature,
			&caseMonitoring.Pulse,
			&caseMonitoring.Respiratory,
			&caseMonitoring.PressureSis,
			&caseMonitoring.PressureDis,
			&caseMonitoring.TherapyPlan,
			&caseMonitoring.MonitoringCategory.Id,
			&caseMonitoring.MonitoringCategory.Name,
			&caseMonitoring.MonitoringDate,
			&caseMonitoring.MonitoringTime,
			&caseMonitoring.MonitoringNote,
			&caseMonitoring.CreateBy,
			&caseMonitoring.CreateDate,
			&caseMonitoring.UpdateBy,
			&caseMonitoring.UpdateDate,
			&caseMonitoring.IsDeleted,
			&caseMonitoring.GeneralCondition,
			&caseMonitoring.HospitalizeIndication,
			&caseMonitoring.Cause,
			&caseMonitoring.CaseAssessment.Id,
			&caseMonitoring.CaseAssessment.RoomTypeId,
			&caseMonitoring.RoomType.Name,
			&caseMonitoring.CaseAssessment.RoomClassId,
			&caseMonitoring.RoomClass.Name,
			&caseMonitoring.CaseAssessment.MedicNo,
			&caseMonitoring.CaseAssessment.RoomNo,
			&caseMonitoring.CaseAssessment.Procedures,
			&caseMonitoring.CaseAssessment.PractitionerName,
			&caseMonitoring.CaseAssessment.RoomPrice,
			&caseMonitoring.CaseAssessment.CreateBy,
			&caseMonitoring.CaseAssessment.CreateDate,
			&caseMonitoring.CaseAssessment.UpdateBy,
			&caseMonitoring.CaseAssessment.UpdateDate,
			&caseMonitoring.CaseAssessment.IsDeleted,
		)
		if err != nil {
			return models.DTO{}, err
		}
		caseMonitorings = append(caseMonitorings, caseMonitoring)
	}
	response.CaseMonitorings = caseMonitorings

	// **6. Pindah ke hasil query berikutnya (Related Condition)**
	if !rows.NextResultSet() {
		return response, nil
	}
	var caseRelatedConditions []entities.CaseRelatedCondition
	for rows.Next() {
		var caseRelatedCondition entities.CaseRelatedCondition
		err := rows.Scan(
			&caseRelatedCondition.Id,
			&caseRelatedCondition.CaseId,
			&caseRelatedCondition.RelatedCondition.Id,
			&caseRelatedCondition.RelatedCondition.Name,
			&caseRelatedCondition.CreateBy,
			&caseRelatedCondition.CreateDate,
			&caseRelatedCondition.UpdateBy,
			&caseRelatedCondition.UpdateDate,
			&caseRelatedCondition.IsDeleted,
		)
		if err != nil {
			return models.DTO{}, err
		}
		caseRelatedConditions = append(caseRelatedConditions, caseRelatedCondition)
	}
	response.CaseRelatedConditions = caseRelatedConditions

	// **Commit transaksi jika semua sukses**
	err = tx.Commit()
	if err != nil {
		log.Println("Error committing transaction:", err)
		return models.DTO{}, err
	}

	return response, nil
}

// func (repository *CaseRepositoryImpl) ReadPreAdmission(ctx context.Context, db *sql.DB, request models.DTO) (models.DTO, error) {

// 	query := `
// 						BEGIN TRANSACTION;
// 							-- GET ACTIVITY
// 							SELECT
// 								a.id AS 'Id',
// 								a.case_id AS 'CaseId',
// 								a.activity_process AS 'ActivityProcess',
// 								acm.id AS 'ActivityCategoryId',
// 								acm.name AS 'ActivityCategoryName',
// 								asm.id AS 'ActivitySubjectId',
// 								asm.name AS 'ActivitySubjectName',
// 								s.id AS 'ActivityStatusI',
// 								s.name AS 'ActivityStatusName',
// 								s.code AS 'ActivityStatusCode',
// 								s.group_name AS 'ActivityStatusGroupName',
// 								s.status_desc AS 'ActivityStatusDesc',
// 								a.notes AS 'Notes',
// 								a.open_date AS 'OpenDate',
// 								a.open_user AS 'OpenUser',
// 								a.inprogress_date AS 'InProgressDate',
// 								a.inprogress_user AS 'InProgressUser',
// 								a.done_date AS 'DoneDate',
// 								a.done_user AS 'DoneUser',
// 								a.created_date AS 'CreatedDate',
// 								a.created_by AS 'CreatedBy',
// 								(
// 									SELECT
// 										COUNT(*)
// 									FROM
// 										activity_remark
// 									WHERE
// 										activity_id = a.id
// 								) AS 'RemarkCount'
// 							FROM
// 								activity a
// 								JOIN activity_category_master acm ON a.activity_category_id = acm.id
// 								JOIN activity_subject_master asm ON a.activity_subject_id = asm.id
// 								JOIN status s ON a.activity_status_id = s.id
// 							WHERE
// 								a.case_id = @caseId
// 								-- AND s.id = @statusId

// 							-- MEMBER INFORMATION
// 							SELECT
// 								DISTINCT b.id,
// 								b.member_name AS 'patientName',
// 								b.birthdate AS 'birthDate',
// 								b.client_card_no AS 'cardNumber',
// 								b.client_member_id AS 'memberId',
// 								bp.id AS 'beneficiaryPlanId',
// 								bp.plan_id,
// 								ipol.id,
// 								ipol.policy_no AS 'indPolicyNo',
// 								b.join_date AS 'joinDate',
// 								b.experied_date AS 'expiredDate',
// 								pol.Id AS 'idPolicy',
// 								pol.policy_no AS 'policyHolder',
// 								corp.Id AS 'corporateId',
// 								corp.corporate_name AS 'corporateName',
// 								pay.Id AS 'payerId',
// 								pay.payer_name AS 'payerName'
// 							FROM
// 								beneficiary b
// 								INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id
// 								LEFT JOIN ind_policy ipol ON bp.id = ipol.beneficiary_plan_id
// 								INNER JOIN policy pol ON b.policy_id = pol.Id
// 								INNER JOIN corporate corp ON pol.corporate_id = corp.Id
// 								INNER JOIN payer pay ON corp.payer_id = pay.Id
// 							WHERE
// 								b.id = 33350;

// 							-- CASES ADMISSION / PRE ADMISSION AND STATUS ---QUERY GET CASES
// 							SELECT
// 								[c].[id] as 'casesId',
// 								[ms].Id as 'medicalServiceId',
// 								[ms].[name] as 'medicalService',
// 								[sm].[id] as 'subMedicalId',
// 								[sm].[name] as 'subMedicalService',
// 								[pm].[id] as 'planId',
// 								[pm].[name] as 'plan',
// 								[pm].[code] as 'codePlan',
// 								[b].[id] as 'beneficiaryId',
// 								[b].[member_name] as 'memberName',
// 								[ct].[id] as 'claimTypeId',
// 								[ct].[name] as 'claimType',
// 								[st].[id] as 'statusId',
// 								[st].[name] as 'status',
// 								[c].[case_no],
// 								[c].[admission_date],
// 								[c].[discharge_date],
// 								[c].[registration_date],
// 								[c].[initial_diagnose_icd_id],
// 								[icd1].[icd_code] as 'initialdiagnoseCode1',
// 								[icd1].[icd_description] as 'initialdiagnoseDesc1',
// 								[c].[initial_diagnose_icd_2_id],
// 								[icd2].[icd_code] as 'initialdiagnoseCode2',
// 								[icd2].[icd_description] as 'initialdiagnoseDesc2',
// 								[c].[initial_diagnose_icd_3_id],
// 								[icd3].[icd_code] as 'initialdiagnoseCode3',
// 								[icd3].[icd_description] as 'initialdiagnoseDesc3',
// 								[c].[initial_diagnose_icd_4_id],
// 								[icd4].[icd_code] as 'initialdiagnoseCode4',
// 								[icd4].[icd_description] as 'initialdiagnoseDesc4',
// 								[c].[initial_diagnose_icd_5_id],
// 								[icd5].[icd_code] as 'initialdiagnoseCode5',
// 								[icd5].[icd_description] as 'initialdiagnoseDesc5',
// 								[c].[initial_diagnose_date],
// 								[c].[initial_diagnose_cause],
// 								[c].[final_diagnose_icd_1_id],
// 								[icd6].[icd_code] as 'finaldiagnoseCode1',
// 								[icd6].[icd_description] as 'finaldiagnoseDesc1',
// 								[c].[final_diagnose_icd_2_id],
// 								[icd7].[icd_code] as 'finaldiagnoseCode2',
// 								[icd7].[icd_description] as 'finaldiagnoseDesc2',
// 								[c].[final_diagnose_icd_3_id],
// 								[icd8].[icd_code] as 'finaldiagnoseCode3',
// 								[icd8].[icd_description] as 'finaldiagnoseDesc3',
// 								[c].[final_diagnose_icd_4_id],
// 								[icd9].[icd_code] as 'finaldiagnoseCode4',
// 								[icd9].[icd_description] as 'finaldiagnoseDesc4',
// 								[c].[final_diagnose_icd_5_id],
// 								[icd10].[icd_code] as 'finaldiagnoseCode5',
// 								[icd10].[icd_description] as 'finaldiagnoseDesc5',
// 								[c].[final_diagnose_cause],
// 								[c].[remarks],
// 								[c].[requestor_type_id],
// 								[c].[path_beneficiary_signature],
// 								[c].[path_beneficiary_photo],
// 								[c].[path_beneficiary_id_card],
// 								[c].[case_id],
// 								[c].[beneficiary_plan_id],
// 								[c].[create_by],
// 								[c].[create_date],
// 								[c].[update_by],
// 								[c].[update_date],
// 								[c].[isDeleted],
// 								[c].[doctor_name],
// 								[c].[reason],
// 								[c].[link_case_id],
// 								[c].[is_highPlan],
// 								[c].[reason_claim_type_id]
// 							FROM
// 								[cases] [c]
// 								JOIN [medical_service] [ms] ON [ms].[Id] = [c].[medical_service_id]
// 								JOIN [sub_medical_service] [sm] ON [sm].[id] = [c].[sub_medical_service_id]
// 								INNER JOIN beneficiary b ON b.id = c.beneficiary_id
// 								INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id
// 								and bp.plan_id = c.plan_id --UPDATE
// 								INNER JOIN plan_master pm ON pm.Id = bp.plan_id --AND b.id = bp.beneficiary_id
// 								INNER JOIN claim_type ct ON ct.id = c.claim_type_id
// 								INNER JOIN status st ON st.id = c.case_status_id
// 								LEFT JOIN icd icd1 ON icd1.id = c.initial_diagnose_icd_id
// 								LEFT JOIN icd icd2 ON icd2.id = c.initial_diagnose_icd_2_id
// 								LEFT JOIN icd icd3 ON icd3.id = c.initial_diagnose_icd_3_id
// 								LEFT JOIN icd icd4 ON icd4.id = c.initial_diagnose_icd_4_id
// 								LEFT JOIN icd icd5 ON icd5.id = c.initial_diagnose_icd_5_id
// 								LEFT JOIN icd icd6 ON icd6.id = c.final_diagnose_icd_1_id
// 								LEFT JOIN icd icd7 ON icd7.id = c.final_diagnose_icd_2_id
// 								LEFT JOIN icd icd8 ON icd8.id = c.final_diagnose_icd_3_id
// 								LEFT JOIN icd icd9 ON icd9.id = c.final_diagnose_icd_4_id
// 								LEFT JOIN icd icd10 ON icd10.id = c.final_diagnose_icd_5_id
// 							WHERE
// 								[c].[isDeleted] = 0
// 								AND [c].[id] = 71232 --@Id --70941

// 							-- DOCUMENT CHECKLIST
// 							SELECT
// 								DISTINCT c.id AS 'caseId',
// 								adc.id AS 'idDocChecklist',
// 								adc.is_marked AS 'isMarked',
// 								dsm.id AS 'idSection',
// 								dsm.name AS 'sectionProcess',
// 								dcm.id AS 'idCategory',
// 								dcm.name AS 'categoryDocument',
// 								dtm.id AS 'idType',
// 								dtm.name AS 'documentType',
// 								ac.id AS 'idActivity',
// 								ac.activity_status_id AS 'idActivityStatus',
// 								stat.name AS 'statusActivity',
// 								adc.created_by AS 'createdBy',
// 								adc.created_date AS 'createdDate',
// 								adc.marked_by AS 'markedBy',
// 								adc.marked_date AS 'markedDate'
// 							FROM
// 								activity_doc_checklist adc
// 								INNER JOIN activity ac ON ac.id = adc.activity_id
// 								INNER JOIN cases c ON c.id = ac.case_id
// 								INNER JOIN doc_section_master dsm ON dsm.id = adc.doc_section_id
// 								INNER JOIN doc_category_master dcm ON dcm.id = adc.doc_category_id
// 								INNER JOIN doc_type_master dtm ON dtm.id = adc.doc_type_id
// 								INNER JOIN status stat ON stat.id = ac.activity_status_id
// 							WHERE
// 								ac.case_id = 71232 --@id;

// 							--ASESSMENT
// 							-- MONITORING & ASSESMMENT
// 							SELECT
// 								cm.id 'caseMonitoringId',
// 								cm.case_id 'caseId',
// 								cm.symptom,
// 								cm.symptom_date,
// 								cm.symptom_time,
// 								cm.temperature,
// 								cm.pulse,
// 								cm.respiratory,
// 								cm.pressure_sis,
// 								cm.pressure_dis,
// 								cm.therapy_plan,
// 								cm.monitoring_category_id,
// 								mc.name as [category],
// 								cm.monitoring_date,
// 								cm.monitoring_time,
// 								cm.monitoring_note,
// 								cm.create_by,
// 								cm.create_date,
// 								cm.update_by,
// 								cm.update_date,
// 								cm.isDeleted,
// 								cm.generalCondition,
// 								cm.hospitalizeIndication,
// 								cm.cause,
// 								ca.id,
// 								ca.room_type_id,
// 								rt.name as [roomType],
// 								ca.room_class_id,
// 								rc.name as [roomClass],
// 								ca.medic_no,
// 								ca.room_no,
// 								ca.procedures,
// 								ca.practitioner_name,
// 								ca.room_price,
// 								ca.create_by,
// 								ca.create_date,
// 								ca.update_by,
// 								ca.update_date,
// 								ca.isDeleted
// 							FROM
// 								case_monitoring cm
// 								JOIN cases c ON c.id = cm.case_id
// 								JOIN monitoring_category mc ON cm.monitoring_category_id = mc.id
// 								LEFT JOIN case_assessment ca ON cm.id = ca.case_monitoring_id
// 								LEFT JOIN room_type rt ON ca.room_type_id = rt.id
// 								LEFT JOIN room_class rc ON ca.room_class_id = rc.id
// 							WHERE
// 								cm.case_id = 71232 --@id ---caseid

// 							--RELATED CONDITON
// 							--SELECT*FROM related_condition
// 							SELECT
// 								crc.id,
// 								crc.case_id,
// 								crc.related_condition_id,
// 								rc.name,
// 								crc.create_by,
// 								crc.create_date,
// 								crc.update_by,
// 								crc.update_date,
// 								crc.isDeleted
// 							FROM
// 								case_related_condition crc
// 								LEFT JOIN related_condition rc ON crc.related_condition_id = rc.id
// 								JOIN cases c ON c.id = crc.case_id
// 							WHERE
// 								crc.case_id = 71232 --@Id --caseid
// 						COMMIT TRANSACTION;
// 	`

// 	response := *models.NewDTO()

// 	params := []interface{}{
// 		request.Status.Id,
// 		// helpers.ToSQLDateTimeString(request.UpdateDate),
// 	}

// 	log.Println("Query with params:", helpers.BindParams(query, params))

// 	err := db.QueryRowContext(ctx, query, params).Scan(
// 		&response.Activity.Case.Id,
// 		&response.Activity.Case.CaseId,
// 		&response.Activity.ActivityProcess,
// 		&response.Activity.ActivityCategory.Id,
// 		&response.Activity.ActivityCategory.Name,
// 		&response.Activity.ActivitySubject.Id,
// 		&response.Activity.ActivitySubject.Name,
// 		&response.Activity.Status.Id,
// 		&response.Activity.Status.Name,
// 		&response.Activity.Status.Code,
// 		&response.Activity.Status.GroupName,
// 		&response.Activity.Status.StatusDesc,
// 		&response.Activity.Notes,
// 		&response.Activity.OpenDate,
// 		&response.Activity.OpenUser,
// 		&response.Activity.InProgressDate,
// 		&response.Activity.InProgressUser,
// 		&response.Activity.DoneDate,
// 		&response.Activity.DoneUser,
// 		&response.Activity.CreatedDate,
// 		&response.Activity.CreatedBy,
// 		//
// 		&response.Beneficiary.Id,
// 		&response.Beneficiary.MemberName,
// 		&response.Beneficiary.Birthdate,
// 		&response.Beneficiary.ClientCardNo,
// 		&response.Beneficiary.ClientMemberId,
// 		&response.Beneficiary.BeneficiaryPlan.Id,
// 		&response.Beneficiary.BeneficiaryPlan.PlanId,
// 		&response.Beneficiary.IndPolicy.Id,
// 		&response.Beneficiary.IndPolicy.PolicyNo,
// 		&response.Beneficiary.JoinDate,
// 		&response.Beneficiary.ExpiredDate,
// 		&response.Beneficiary.Policy.Id,
// 		&response.Beneficiary.Policy.PolicyNo,
// 		&response.Beneficiary.Corporate.Id,
// 		&response.Beneficiary.Corporate.CorporateName,
// 		&response.Beneficiary.Payer.Id,
// 		&response.Beneficiary.Payer.PayerName,
// 		//
// 		&response.Case.Id,
// 		&response.Case.MedicalService.Id,
// 		&response.Case.MedicalService.Name,
// 		&response.Case.SubMedicalService.Id,
// 		&response.Case.SubMedicalService.Name,
// 		&response.Case.PlanMaster.Id,
// 		&response.Case.PlanMaster.Name,
// 		&response.Case.PlanMaster.Code,
// 		&response.Case.Beneficiary.Id,
// 		&response.Case.Beneficiary.MemberName,
// 		&response.Case.ClaimType.Id,
// 		&response.Case.ClaimType.Name,
// 		&response.Case.Status.Id,
// 		&response.Case.Status.Name,
// 		&response.Case.CaseNo,
// 		&response.Case.AdmissionDate,
// 		&response.Case.DischargeDate,
// 		&response.Case.RegistrationDate,
// 		&response.Case.InitialDiagnoseIcdId,
// 		&response.Case.InitialDiagnoseIcd1.DiagnoseCode,
// 		&response.Case.InitialDiagnoseIcd1.DiagnoseDesc,
// 		&response.Case.InitialDiagnoseIcd2Id,
// 		&response.Case.InitialDiagnoseIcd2.DiagnoseCode,
// 		&response.Case.InitialDiagnoseIcd2.DiagnoseDesc,
// 		&response.Case.InitialDiagnoseIcd3Id,
// 		&response.Case.InitialDiagnoseIcd3.DiagnoseCode,
// 		&response.Case.InitialDiagnoseIcd3.DiagnoseDesc,
// 		&response.Case.InitialDiagnoseIcd4Id,
// 		&response.Case.InitialDiagnoseIcd4.DiagnoseCode,
// 		&response.Case.InitialDiagnoseIcd4.DiagnoseDesc,
// 		&response.Case.InitialDiagnoseIcd5Id,
// 		&response.Case.InitialDiagnoseIcd5.DiagnoseCode,
// 		&response.Case.InitialDiagnoseIcd5.DiagnoseDesc,
// 		&response.Case.InitialDiagnoseDate,
// 		&response.Case.InitialDiagnoseCause,
// 		&response.Case.FinalDiagnoseIcd1Id,
// 		&response.Case.FinalDiagnoseIcd1.DiagnoseCode,
// 		&response.Case.FinalDiagnoseIcd1.DiagnoseDesc,
// 		&response.Case.FinalDiagnoseIcd2Id,
// 		&response.Case.FinalDiagnoseIcd2.DiagnoseCode,
// 		&response.Case.FinalDiagnoseIcd2.DiagnoseDesc,
// 		&response.Case.FinalDiagnoseIcd3Id,
// 		&response.Case.FinalDiagnoseIcd3.DiagnoseCode,
// 		&response.Case.FinalDiagnoseIcd3.DiagnoseDesc,
// 		&response.Case.FinalDiagnoseIcd4Id,
// 		&response.Case.FinalDiagnoseIcd4.DiagnoseCode,
// 		&response.Case.FinalDiagnoseIcd4.DiagnoseDesc,
// 		&response.Case.FinalDiagnoseIcd5Id,
// 		&response.Case.FinalDiagnoseIcd5.DiagnoseCode,
// 		&response.Case.FinalDiagnoseIcd5.DiagnoseDesc,
// 		&response.Case.FinalDiagnoseCause,
// 		&response.Case.Remarks,
// 		&response.Case.RequestorTypeId,
// 		&response.Case.PathBeneficiarySignature,
// 		&response.Case.PathBeneficiaryPhoto,
// 		&response.Case.PathBeneficiaryIdCard,
// 		&response.Case.CaseId,
// 		&response.Case.BeneficiaryPlanId,
// 		&response.Case.CreateBy,
// 		&response.Case.CreateDate,
// 		&response.Case.UpdateBy,
// 		&response.Case.UpdateDate,
// 		&response.Case.IsDeleted,
// 		&response.Case.DoctorName,
// 		&response.Case.Reason,
// 		&response.Case.LinkCaseId,
// 		&response.Case.IsHighPlan,
// 		&response.Case.ReasonClaimTypeId,
// 		//
// 		&response.ActivityDocChecklist.Case.Id,
// 		&response.ActivityDocChecklist.Id,
// 		&response.ActivityDocChecklist.IsMarked,
// 		&response.ActivityDocChecklist.DocSection.Id,
// 		&response.ActivityDocChecklist.DocSection.Name,
// 		&response.ActivityDocChecklist.DocCategory.Id,
// 		&response.ActivityDocChecklist.DocCategory.Name,
// 		&response.ActivityDocChecklist.DocType.Id,
// 		&response.ActivityDocChecklist.DocType.Name,
// 		&response.ActivityDocChecklist.Activity.Id,
// 		&response.ActivityDocChecklist.Activity.ActivityStatusId,
// 		&response.ActivityDocChecklist.Status.Name,
// 		&response.ActivityDocChecklist.CreatedBy,
// 		&response.ActivityDocChecklist.CreatedDate,
// 		&response.ActivityDocChecklist.MarkedBy,
// 		&response.ActivityDocChecklist.MarkedDate,
// 		//
// 		&response.CaseMonitoring.Id,
// 		&response.CaseMonitoring.CaseId,
// 		&response.CaseMonitoring.Symptom,
// 		&response.CaseMonitoring.SymptomDate,
// 		&response.CaseMonitoring.SymptomTime,
// 		&response.CaseMonitoring.Temperature,
// 		&response.CaseMonitoring.Pulse,
// 		&response.CaseMonitoring.Respiratory,
// 		&response.CaseMonitoring.PressureSis,
// 		&response.CaseMonitoring.PressureDis,
// 		&response.CaseMonitoring.TherapyPlan,
// 		&response.CaseMonitoring.MonitoringCategory.Id,
// 		&response.CaseMonitoring.MonitoringCategory.Name,
// 		&response.CaseMonitoring.MonitoringDate,
// 		&response.CaseMonitoring.MonitoringTime,
// 		&response.CaseMonitoring.MonitoringNote,
// 		&response.CaseMonitoring.CreateBy,
// 		&response.CaseMonitoring.CreateDate,
// 		&response.CaseMonitoring.UpdateBy,
// 		&response.CaseMonitoring.UpdateDate,
// 		&response.CaseMonitoring.IsDeleted,
// 		&response.CaseMonitoring.GeneralCondition,
// 		&response.CaseMonitoring.HospitalizeIndication,
// 		&response.CaseMonitoring.Cause,
// 		&response.CaseMonitoring.CaseAssessment.Id,
// 		&response.CaseMonitoring.CaseAssessment.RoomTypeId,
// 		&response.CaseMonitoring.RoomType.Name,
// 		&response.CaseMonitoring.CaseAssessment.RoomClassId,
// 		&response.CaseMonitoring.RoomClass.Name,
// 		&response.CaseAssessment.MedicNo,
// 		&response.CaseAssessment.RoomNo,
// 		&response.CaseAssessment.Procedures,
// 		&response.CaseAssessment.PractitionerName,
// 		&response.CaseAssessment.RoomPrice,
// 		&response.CaseAssessment.CreateBy,
// 		&response.CaseAssessment.CreateDate,
// 		&response.CaseAssessment.UpdateBy,
// 		&response.CaseAssessment.UpdateDate,
// 		&response.CaseAssessment.IsDeleted,
// 		//
// 		&response.CaseRelatedCondition.Id,
// 		&response.CaseRelatedCondition.CaseId,
// 		&response.CaseRelatedCondition.RelatedConditionId,
// 		&response.RelatedCondition.Name,
// 		&response.CaseRelatedCondition.CreateBy,
// 		&response.CaseRelatedCondition.CreateDate,
// 		&response.CaseRelatedCondition.UpdateBy,
// 		&response.CaseRelatedCondition.UpdateDate,
// 		&response.CaseRelatedCondition.IsDeleted,
// 	)

// 	if err != nil {
// 		return *models.NewDTO(), err
// 	}

// 	return response, nil
// }

func (repository *CaseRepositoryImpl) ReadPreAdmissionByCaseId(ctx context.Context, tx *sql.Tx, caseId int) (entities.Case, error) {
	log.Println("Case Repository, ReadPreAdmissionById")

	query := `
		SELECT 
			id AS Id,
			medical_service_id AS MedicalServiceId,
			sub_medical_service_id AS SubMedicalServiceId,
			plan_id AS PlanId,
			provider_id AS ProviderId,
			beneficiary_id,
			claim_type_id AS ClaimTypeId,
			case_status_id,
			case_no,
			admission_date AS AdmissionDate,
			registration_date AS RegisterDate,
			doctor_name AS DoctorName,
			requestor_type_id,
			remarks AS Remarks,
			case_id,
			create_by,
			create_date,
			isDeleted,
			doctor_name,
			beneficiary_plan_id,
			update_by AS UpdatedBy,
			update_date AS UpdatedDate
		FROM cases
		WHERE id = ?
	`
	param := []interface{}{caseId}
	log.Println(helpers.BindParams(query, param))

	row := tx.QueryRowContext(ctx, query, param...)

	caseEntity := *entities.NewCase()

	err := row.Scan(
		&caseEntity.Id,
		&caseEntity.MedicalServiceId,
		&caseEntity.SubMedicalServiceId,
		&caseEntity.PlanId,
		&caseEntity.ProviderId,
		&caseEntity.BeneficiaryId,
		&caseEntity.ClaimTypeId,
		&caseEntity.CaseStatusId,
		&caseEntity.CaseNo,
		&caseEntity.AdmissionDate,
		&caseEntity.RegistrationDate,
		&caseEntity.DoctorName,
		&caseEntity.RequestorTypeId,
		&caseEntity.Remarks,
		&caseEntity.CaseId,
		&caseEntity.CreateBy,
		&caseEntity.CreateDate,
		&caseEntity.IsDeleted,
		&caseEntity.DoctorName,
		&caseEntity.BeneficiaryPlanId,
		&caseEntity.UpdateBy,
		&caseEntity.UpdateDate,
	)

	if err != nil {
		log.Println("Error scanning row:", err)
		return *entities.NewCase(), err
	}

	return caseEntity, nil
}

func (repository *CaseRepositoryImpl) PatchPreDiagnose(ctx context.Context, db *sql.DB, request entities.Case) (bool, error) {
	log.Println("Case Repository, UpdatePreDiagnose")

	query := `
		UPDATE 
			cases 
		SET 
			initial_diagnose_icd_id = ?, 
			initial_diagnose_icd_2_id = ?, 
			initial_diagnose_icd_3_id = ?, 
			initial_diagnose_icd_4_id = ?, 
			initial_diagnose_icd_5_id = ?, 
			initial_diagnose_date = ? -- initialDiganoseDate Hardcode UI
		WHERE 
			id = ?
	`

	params := []interface{}{
		request.InitialDiagnoseIcdId,
		request.InitialDiagnoseIcd2Id,
		request.InitialDiagnoseIcd3Id,
		request.InitialDiagnoseIcd4Id,
		request.InitialDiagnoseIcd5Id,
		request.InitialDiagnoseDate,
		request.Id,
	}

	log.Println("Query with params filled:", helpers.BindParams(query, params))

	_, err := db.ExecContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return false, err
	}

	return true, nil
}

func (repository *CaseRepositoryImpl) UpdateStatusApproval(ctx context.Context, db *sql.DB, request entities.Case) (bool, error) {
	log.Println("Case Repository, UpdateStatusApproval")

	query := `
		UPDATE 
			cases 
		SET 
			[case_status_id] = ?, 
			[reason] = ?, --Untuk Special Instruction dan Reject Reason
			[update_by] = ?, --dari token
			[update_date] = ? 
		WHERE 
			[id] = ?
	`

	params := []interface{}{
		request.Status.Id,
		request.Reason,
		request.UpdateBy,
		helpers.ToSQLDateTimeString(request.UpdateDate),
		request.Id,
	}

	log.Println("Query with params filled:", helpers.BindParams(query, params))

	_, err := db.ExecContext(ctx, query, params...)

	if err != nil {
		log.Println("Error executing query:", err)
		return false, err
	}

	return true, nil
}

func (repository *CaseRepositoryImpl) ReadCaseSummary(ctx context.Context, db *sql.DB, caseId int, beneficiaryId int) (*models.DTO_CaseSummary, error) {
	log.Println("Case repository, ReadCaseSummary method")

	// Mulai transaksi
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Println("Error starting transaction:", err)
		return &models.DTO_CaseSummary{}, err
	}
	defer tx.Rollback() // Rollback otomatis jika terjadi error sebelum commit

	var dto = models.NewDTO_CaseSummary()

	// 1. Query Member Information
	queryMember := `
	SELECT DISTINCT
		b.id,
		b.member_name AS 'patientName',
		b.birthdate AS 'birthDate',
		b.client_card_no AS 'cardNumber',
		b.client_member_id AS 'memberId',
		bp.id AS 'beneficiaryPlanId',
		bp.plan_id,
		ipol.id,
		ipol.policy_no AS 'indPolicyNo',
		b.join_date AS 'joinDate',
		b.experied_date AS 'expiredDate',
		pol.Id AS 'idPolicy', 
		pol.policy_no AS 'policyHolder',
		corp.Id AS 'corporateId',
		corp.corporate_name AS 'corporateName',
		pay.Id AS 'payerId',
		pay.payer_name AS 'payerName'
	FROM beneficiary b
		INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id
		LEFT JOIN ind_policy ipol ON bp.id = ipol.beneficiary_plan_id 
		INNER JOIN policy pol ON b.policy_id = pol.Id  
		INNER JOIN corporate corp ON pol.corporate_id = corp.Id
		INNER JOIN payer pay ON corp.payer_id = pay.Id
	WHERE b.id = ? ;`

	rows, err := tx.QueryContext(ctx, queryMember, beneficiaryId)
	log.Println("QueryMember:", queryMember)
	log.Println("BeneficiaryId:", beneficiaryId)

	if err != nil {
		log.Println("Error executing queryMember:", err)
		return nil, err
	}
	defer rows.Close()

	members := []models.CaseSummary_MemberInformation{}

	for rows.Next() {
		member := models.NewCaseSummary_MemberInformation()

		err := rows.Scan(
			&member.Beneficiary.Id,
			&member.Beneficiary.MemberName,
			&member.Beneficiary.Birthdate,
			&member.Beneficiary.ClientCardNo,
			&member.Beneficiary.ClientMemberId,
			&member.Beneficiary.BeneficiaryPlan.Id,
			&member.Beneficiary.BeneficiaryPlan.PlanId,
			&member.IndPolicy.Id,
			&member.IndPolicy.PolicyNo,
			&member.Beneficiary.JoinDate,
			&member.Beneficiary.ExpiredDate,
			&member.Policy.Id,
			&member.Policy.PolicyNo,
			&member.Corporate.Id,
			&member.Corporate.CorporateName,
			&member.Payer.Id,
			&member.Payer.PayerName,
		)
		if err != nil {
			log.Println("Error scanning Member Information:", err)
			return nil, err
		}
		members = append(members, *member)
	}
	dto.MememberInformation = members

	// 2. Query Case Details
	queryCaseDetails := `
	SELECT  
		[c].[id] as 'casesId', 
		[ms].Id as 'medicalServiceId', [ms].[name] as 'medicalService',
		[sm].[id] as 'subMedicalId', [sm].[name] as 'subMedicalService',
		[pm].[id] as 'planId', [pm].[name] as 'plan', [pm].[code] as 'codePlan', 
		[p].[id] as 'providerId', [p].name as 'providerName',
		[b].[id] as 'beneficiaryId', [b].[member_name] as 'memberName',
		b.id, b.member_name AS 'patientName', b.birthdate AS 'birthDate',
		b.client_card_no AS 'cardNumber', b.client_member_id AS 'memberId',
		bp.id AS 'beneficiaryPlanId', bp.plan_id, ipol.id, ipol.policy_no AS 'indPolicyNo', 
		b.join_date AS 'joinDate', b.experied_date AS 'expiredDate', pol.Id AS 'idPolicy', 
		pol.policy_no AS 'policyHolder',  corp.Id AS 'corporateId', corp.corporate_name AS 'corporateName', 
		pay.Id AS 'payerId', pay.payer_name AS 'payerName',
		[ct].[id] as 'claimTypeId', [ct].[name] as 'claimType', 
		[st].[id] as 'statusId', [st].[name] as 'status', 
		[c].[case_no], [c].[admission_date], [c].[discharge_date], [c].[registration_date],
		[c].[initial_diagnose_icd_id], [icd1].[icd_code] as 'initialdiagnoseCode1', [icd1].[icd_description] as 'initialdiagnoseDesc1',
		[c].[initial_diagnose_icd_2_id],[icd2].[icd_code] as 'initialdiagnoseCode2', [icd2].[icd_description] as 'initialdiagnoseDesc2',
		[c].[initial_diagnose_icd_3_id],[icd3].[icd_code] as 'initialdiagnoseCode3', [icd3].[icd_description] as 'initialdiagnoseDesc3',
		[c].[initial_diagnose_icd_4_id], [icd4].[icd_code] as 'initialdiagnoseCode4', [icd4].[icd_description] as 'initialdiagnoseDesc4',
		[c].[initial_diagnose_icd_5_id], [icd5].[icd_code] as 'initialdiagnoseCode5', [icd5].[icd_description] as 'initialdiagnoseDesc5',
		[c].[initial_diagnose_date], [c].[initial_diagnose_cause],
		[c].[final_diagnose_icd_1_id], [icd6].[icd_code] as 'finaldiagnoseCode1', [icd6].[icd_description] as 'finaldiagnoseDesc1',
		[c].[final_diagnose_icd_2_id], [icd7].[icd_code] as 'finaldiagnoseCode2', [icd7].[icd_description] as 'finaldiagnoseDesc2',
		[c].[final_diagnose_icd_3_id], [icd8].[icd_code] as 'finaldiagnoseCode3', [icd8].[icd_description] as 'finaldiagnoseDesc3',
		[c].[final_diagnose_icd_4_id], [icd9].[icd_code] as 'finaldiagnoseCode4', [icd9].[icd_description] as 'finaldiagnoseDesc4',
		[c].[final_diagnose_icd_5_id], [icd10].[icd_code] as 'finaldiagnoseCode5', [icd10].[icd_description] as 'finaldiagnoseDesc5',
		[c].[final_diagnose_cause], [c].[remarks], [c].[requestor_type_id], [c].[path_beneficiary_signature], [c].[path_beneficiary_photo],
		[c].[path_beneficiary_id_card], [c].[case_id], [c].[beneficiary_plan_id],
		[c].[create_by], [c].[create_date], [c].[update_by], [c].[update_date], [c].[isDeleted],
		[c].[doctor_name], [c].[reason], [c].[link_case_id], [c].[is_highPlan], [c].[reason_claim_type_id]
	FROM [cases] [c]
		JOIN [medical_service] [ms] ON [ms].[Id] = [c].[medical_service_id]
		JOIN [sub_medical_service] [sm] ON [sm].[id] = [c].[sub_medical_service_id]
		INNER JOIN beneficiary b ON b.id = c.beneficiary_id
		INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id and bp.plan_id = c.plan_id --UPDATE
		INNER JOIN plan_master pm ON pm.Id = bp.plan_id 
		INNER JOIN claim_type ct ON ct.id = c.claim_type_id
		INNER JOIN status st ON st.id = c.case_status_id
		LEFT JOIN icd icd1 ON icd1.id = c.initial_diagnose_icd_id
		LEFT JOIN icd icd2 ON icd2.id = c.initial_diagnose_icd_2_id
		LEFT JOIN icd icd3 ON icd3.id = c.initial_diagnose_icd_3_id
		LEFT JOIN icd icd4 ON icd4.id = c.initial_diagnose_icd_4_id
		LEFT JOIN icd icd5 ON icd5.id = c.initial_diagnose_icd_5_id
		LEFT JOIN icd icd6 ON icd6.id = c.final_diagnose_icd_1_id
		LEFT JOIN icd icd7 ON icd7.id = c.final_diagnose_icd_2_id
		LEFT JOIN icd icd8 ON icd8.id = c.final_diagnose_icd_3_id
		LEFT JOIN icd icd9 ON icd9.id = c.final_diagnose_icd_4_id
		LEFT JOIN icd icd10 ON icd10.id = c.final_diagnose_icd_5_id
		LEFT JOIN provider p ON c.provider_id = p.id
		LEFT JOIN ind_policy ipol ON bp.id = ipol.beneficiary_plan_id and ipol.beneficiary_plan_id = c.plan_id
		INNER JOIN policy pol ON b.policy_id = pol.Id  
		INNER JOIN corporate corp ON pol.corporate_id = corp.Id
		INNER JOIN payer pay ON corp.payer_id = pay.Id
	WHERE [c].[isDeleted] = 0 AND [c].[id] = ?
	`

	rows, err = tx.QueryContext(ctx, queryCaseDetails, caseId)
	log.Println("QueryCaseDetails:", queryCaseDetails)
	log.Println("CaseId:", caseId)

	if err != nil {
		log.Println("Error executing queryCaseDetails:", err)
		return nil, err
	}
	defer rows.Close()

	if rows.Next() {
		admission := models.NewCaseSummary_CaseAdmission()

		err := rows.Scan(
			&admission.Case.Id, &admission.MedicalService.Id, &admission.MedicalService.Name,
			&admission.SubMedicalService.Id, &admission.SubMedicalService.Name,
			&admission.PlanMaster.Id, &admission.PlanMaster.Name, &admission.PlanMaster.Code,
			&admission.Provider.Id, &admission.Provider.Name,
			&admission.Beneficiary.Id, &admission.Beneficiary.MemberName,
			&admission.Beneficiary.Id, &admission.Beneficiary.MemberName, &admission.Beneficiary.Birthdate,
			&admission.Beneficiary.ClientCardNo, &admission.Beneficiary.ClientMemberId,
			&admission.BeneficiaryPlan.Id, &admission.BeneficiaryPlan.PlanId,
			&admission.IndPolicy.Id, &admission.IndPolicy.PolicyNo,
			&admission.Beneficiary.JoinDate, &admission.Beneficiary.ExpiredDate,
			&admission.Policy.Id, &admission.Policy.PolicyNo,
			&admission.Corporate.Id, &admission.Corporate.CorporateName,
			&admission.Payer.Id, &admission.Payer.PayerName,
			&admission.ClaimType.Id, &admission.ClaimType.Name,
			&admission.Status.Id, &admission.Status.Name,
			&admission.Case.CaseNo, &admission.Case.AdmissionDate, &admission.Case.DischargeDate,
			&admission.Case.RegistrationDate, &admission.Case.InitialDiagnoseIcdId,
			&admission.Case.InitialDiagnoseIcd1.DiagnoseCode, &admission.Case.InitialDiagnoseIcd1.DiagnoseDesc,
			&admission.Case.InitialDiagnoseIcd2Id, &admission.Case.InitialDiagnoseIcd2.DiagnoseCode, &admission.Case.InitialDiagnoseIcd2.DiagnoseDesc,
			&admission.Case.InitialDiagnoseIcd3Id, &admission.Case.InitialDiagnoseIcd3.DiagnoseCode, &admission.Case.InitialDiagnoseIcd3.DiagnoseDesc,
			&admission.Case.InitialDiagnoseIcd4Id, &admission.Case.InitialDiagnoseIcd4.DiagnoseCode, &admission.Case.InitialDiagnoseIcd4.DiagnoseDesc,
			&admission.Case.InitialDiagnoseIcd5Id, &admission.Case.InitialDiagnoseIcd5.DiagnoseCode, &admission.Case.InitialDiagnoseIcd5.DiagnoseDesc,
			&admission.Case.InitialDiagnoseDate, &admission.Case.InitialDiagnoseCause,
			&admission.Case.FinalDiagnoseIcd1Id, &admission.Case.FinalDiagnoseIcd1.DiagnoseCode, &admission.Case.FinalDiagnoseIcd1.DiagnoseDesc,
			&admission.Case.FinalDiagnoseIcd2Id, &admission.Case.FinalDiagnoseIcd2.DiagnoseCode, &admission.Case.FinalDiagnoseIcd2.DiagnoseDesc,
			&admission.Case.FinalDiagnoseIcd3Id, &admission.Case.FinalDiagnoseIcd3.DiagnoseCode, &admission.Case.FinalDiagnoseIcd3.DiagnoseDesc,
			&admission.Case.FinalDiagnoseIcd4Id, &admission.Case.FinalDiagnoseIcd4.DiagnoseCode, &admission.Case.FinalDiagnoseIcd4.DiagnoseDesc,
			&admission.Case.FinalDiagnoseIcd5Id, &admission.Case.FinalDiagnoseIcd5.DiagnoseCode, &admission.Case.FinalDiagnoseIcd5.DiagnoseDesc,
			&admission.Case.FinalDiagnoseCause, &admission.Case.Remarks, &admission.Case.RequestorTypeId,
			&admission.Case.PathBeneficiarySignature, &admission.Case.PathBeneficiaryPhoto, &admission.Case.PathBeneficiaryIdCard,
			&admission.Case.CaseId, &admission.Case.BeneficiaryPlanId,
			&admission.Case.CreateBy, &admission.Case.CreateDate, &admission.Case.UpdateBy, &admission.Case.UpdateDate, &admission.Case.IsDeleted,
			&admission.Case.DoctorName, &admission.Case.Reason, &admission.Case.LinkCaseId, &admission.Case.IsHighPlan, &admission.Case.ReasonClaimTypeId,
		)
		if err != nil {
			log.Println("Error scanning Case Details:", err)
			return nil, err
		}

		dto.CaseAdmission = *admission
		log.Println("Case Admission:", admission)
	}

	// 3. Query Case Summary
	queryCaseSummary := `
	SELECT DISTINCT
		c.id,
		c.case_id,
		ben.id AS 'benefitId',
		ben.code AS 'Benefit Code',
		ben.name AS 'Benefit Name',
		cd.id AS 'claimDetailId',
		cd.amount_incurred AS 'incurred',
		cd.amount_covered AS 'approved',
		cd.amount_excess AS 'excess',
		cd.remarks,
		cor.id AS 'corporateId',
		cor.corporate_name,
		pay.id AS 'payerId',
		pay.payer_name,
		-- Total Amounts
		(SELECT SUM(cd2.amount_incurred)
		FROM claim_detail cd2
		INNER JOIN claim cl2 ON cl2.id = cd2.claim_id
		WHERE cl2.case_id = c.id) AS 'Total Incurred',
		
		(SELECT SUM(cd2.amount_covered)
		FROM claim_detail cd2
		INNER JOIN claim cl2 ON cl2.id = cd2.claim_id
		WHERE cl2.case_id = c.id) AS 'Total Approved',
		
		(SELECT SUM(cd2.amount_excess)
		FROM claim_detail cd2
		INNER JOIN claim cl2 ON cl2.id = cd2.claim_id
		WHERE cl2.case_id = c.id) AS 'Total Excess'
		
	FROM cases c
		INNER JOIN claim cl ON cl.case_id = c.id
		INNER JOIN claim_detail cd ON cd.claim_id = cl.id
		INNER JOIN benefit ben ON ben.id = cd.benefit_id
		INNER JOIN beneficiary b ON b.id = c.beneficiary_id
		INNER JOIN beneficiary_plan bp ON bp.beneficiary_id = b.id
		INNER JOIN plan_master pm ON pm.id = bp.plan_id AND b.id = bp.beneficiary_id
		INNER JOIN policy pol ON pol.id = b.policy_id
		INNER JOIN corporate cor ON cor.id = pol.corporate_id
		INNER JOIN beneficiary_relation br ON br.id = b.beneficiary_relation_id
		INNER JOIN status st ON st.id = cl.claim_process_status_id
		INNER JOIN claim_type ct ON ct.id = c.claim_type_id
		INNER JOIN provider prov ON prov.id = c.provider_id
		INNER JOIN payer pay ON pay.id = cor.payer_id
	WHERE c.id = ? ;`

	rows, err = tx.QueryContext(ctx, queryCaseSummary, caseId)
	log.Println("QueryCaseSummary:", queryCaseSummary)
	log.Println("CaseId:", caseId)

	if err != nil {
		log.Println("Error executing queryCaseSummary:", err)
		return nil, err
	}
	defer rows.Close()

	billing := models.NewCaseSummary_BillingSummary()

	for rows.Next() {
		var (
			caseId         int
			caseCode       *int
			benefitId      int
			benefitCode    string
			benefitName    string
			claimDetailId  int
			amountIncurred float64
			amountCovered  float64
			amountExcess   float64
			remarks        *string
			corporateId    int
			corporateName  *string
			payerId        int
			payerName      *string
			totalIncurred  float64
			totalApproved  float64
			totalExcess    float64
		)

		err := rows.Scan(
			&caseId, &caseCode,
			&benefitId, &benefitCode, &benefitName,
			&claimDetailId, &amountIncurred, &amountCovered, &amountExcess, &remarks,
			&corporateId, &corporateName,
			&payerId, &payerName,
			&totalIncurred, &totalApproved, &totalExcess,
		)
		if err != nil {
			log.Println("Error scanning Case Summary row:", err)
			return nil, err
		}

		// Simpan hanya satu kali ke BillingSummary jika belum diisi
		if billing.Case.Id == 0 {
			billing.Case.Id = caseId
			billing.Case.CaseId = caseCode
			billing.Case.TotalIncurred = totalIncurred
			billing.Case.TotalApproved = totalApproved
			billing.Case.TotalExcess = totalExcess

			billing.Corporate.Id = corporateId
			billing.Corporate.CorporateName = corporateName

			billing.Payer.Id = payerId
			billing.Payer.PayerName = payerName
		}

		// Tambahkan benefit baru ke slice
		benefit := entities.Benefit{
			Id:   benefitId,
			Code: benefitCode,
			Name: benefitName,
		}
		billing.Benefit = append(billing.Benefit, benefit)

		// Tambahkan claim detail baru ke slice
		claimDetail := entities.ClaimDetail{
			Id:             claimDetailId,
			AmountIncurred: amountIncurred,
			AmountCovered:  amountCovered,
			AmountExcess:   amountExcess,
			Remarks:        remarks,
		}
		billing.ClaimDetail = append(billing.ClaimDetail, claimDetail)
	}

	dto.BillingSummary = *billing
	log.Println("Billing Summary:", billing)

	// **Commit transaksi jika semua sukses**
	err = tx.Commit()
	if err != nil {
		log.Println("Error committing transaction:", err)
		return &models.DTO_CaseSummary{}, err
	}

	return dto, nil
}

func (repository *CaseRepositoryImpl) ReadCurrentStatusCase(ctx context.Context, db *sql.DB, dto models.DTO, caseId int) ([]models.DTO, error) {
	log.Println("Case repository, ReadCurrentStatusCase method")

	query := `
			SELECT 
				c.id as caseId,
				c.case_status_id as caseStatusId,
				stat.Id as statusId,
				stat.name as statusName,
				c.reason as reason
			FROM cases c
			JOIN status stat ON stat.Id = c.case_status_id
			WHERE c.id = ?
			`

	log.Printf("Query: %s\n", query)
	log.Printf("Params: %+v\n", caseId)

	rows, err := db.QueryContext(ctx, query, caseId)
	if err != nil {
		log.Println("Error executing query:", err)
		return nil, err
	}
	defer rows.Close()

	var result []models.DTO

	for rows.Next() {
		currentStatusCase := models.NewDTO()

		err := rows.Scan(
			&currentStatusCase.Case.Id,
			&currentStatusCase.Case.CaseStatusId,
			&currentStatusCase.Status.Id,
			&currentStatusCase.Status.Name,
			&currentStatusCase.Case.Reason,
		)

		if err != nil {
			log.Println("Error scanning row:", err)
			return nil, err
		}

		result = append(result, *currentStatusCase)
	}

	if err := rows.Err(); err != nil {
		log.Println("Error during rows iteration:", err)
		return nil, err
	}

	return result, nil
}
func (repository *CaseRepositoryImpl) ReadBillingCaseInformationByCaseId(ctx context.Context, db *sql.DB, requestDTO models.DTO) ([]*models.DTO, error) {
	log.Println("Case repository, read billing case information by case id: ", requestDTO.Case.Id)

	var responsesDTO []*models.DTO

	query := `
	SELECT 
			TOP 1 c.id AS ID, 
			c.case_id AS CaseID, 
			c.case_no AS CaseNo, 
			c.admission_date AS AdmissionDate, 
			c.discharge_date AS DischargeDate, 
			c.case_status_id AS CaseStatusID, 
			case when c.doctor_name is null then '.' else c.doctor_name end AS DoctorName, 
			c.sub_medical_service_id AS SubMedicalServiceID, 
			(
			select 
				top 1 id 
			from 
				case_monitoring cm 
			where 
				cm.case_id = c.id 
			order by 
				id desc
			) as CaseMonitoringID, 
			sms.name as SubMedicalServiceName, 
			c.medical_service_id AS MedicalServiceID, 
			ms.name MedicalServiceName, 
			c.create_date AS RegisterDate, 
			c.initial_diagnose_icd_id AS InitialDiagnoseICDID, 
			c.initial_diagnose_icd_2_id AS InitialDiagnoseICD2ID, 
			c.initial_diagnose_icd_3_id AS InitialDiagnoseICD3ID,
			c.initial_diagnose_icd_4_id AS InitialDiagnoseICD4ID,
			c.initial_diagnose_icd_5_id AS InitialDiagnoseICD5ID,
			c.final_diagnose_icd_1_id AS FinalDiagnoseICD1ID, 
			c.final_diagnose_icd_2_id AS FinalDiagnoseICD2ID, 
			c.final_diagnose_icd_3_id AS FinalDiagnoseICD3ID, 
			c.final_diagnose_icd_4_id AS FinalDiagnoseICD4ID, 
			c.final_diagnose_icd_5_id AS FinalDiagnoseICD5ID, 
			c.plan_id AS PlanID, 
			c.Reason, 
			c.create_by AS CreateBy, 
			c.create_date AS CreateDate, 
			c.Remarks, 
			cb.invoice_number AS ProviderInvoiceNo, 
			ca.claim_no as ClaimNo, 
			ca.provider_invoice_no ProviderInvoiceNo, 
			pm.code AS PlanCode, 
			cas.medic_no AS MedicalNumber, 
			rc.name AS RoomClass, 
			cas.room_price AS RoomPrice, 
			c.is_highplan AS IsHighPlan, 
			b.id AS ID, 
			b.client_card_no AS ClientCardNo, 
			b.client_member_id AS ClientMemberID, 
			b.member_name AS MemberName, 
			b.join_date AS JoinDate, 
			b.birthdate AS BirthDate, 
			pol.id AS ID, 
			pol.policy_no AS PolicyNo, 
			ip.policy_no AS IndPolicyNo, 
			pol.policy_holder AS PolicyHolder, 
			pol.[start_date] AS StartDate, 
			pol.end_date AS EndDate, 
			pol.policy_information PolicyInformation, 
			corp.id AS ID, 
			corp.corporate_name AS CorporateName, 
			corp.corporate_code AS CorporateCode, 
			pay.id AS ID, 
			pay.payer_name AS PayerName, 
			pay.payer_code AS PayerCode, 
			prov.id AS ID, 
			prov.[name] AS [Name], 
			prov.code AS Code, 
			ct.id AS ID, 
			ct.[name] AS ClaimTypeName, 
			ct.[description] AS ClaimTypeDescription 
		FROM 
		[cases] c 
		INNER JOIN beneficiary b on c.beneficiary_id = b.id 
		INNER JOIN beneficiary_plan bp on b.id = bp.beneficiary_id 
		INNER JOIN [plan_master] pm ON c.plan_id = pm.id 
		INNER JOIN [policy] pol on b.policy_id = pol.id 
		INNER JOIN corporate corp on pol.corporate_id = corp.id 
		INNER JOIN payer pay on corp.payer_id = pay.id 
		INNER JOIN [provider] prov on c.provider_id = prov.id 
		LEFT JOIN ind_policy ip on bp.id = ip.beneficiary_plan_id 
		LEFT JOIN claim_type ct on ct.id = c.claim_type_id 
		LEFT JOIN medical_service ms on ms.id = c.medical_service_id 
		LEFT JOIN sub_medical_service sms on sms.id = c.sub_medical_service_id 
		LEFT JOIN claim ca on c.id = ca.case_id 
		LEFT JOIN case_monitoring_records cm on c.id = cm.case_id 
		LEFT JOIN case_assessment cas on cm.id = cas.case_monitoring_id 
		LEFT JOIN room_class rc on cas.room_class_id = rc.id 
		LEFT JOIN claim_batch_detail cbd on cbd.claim_id = ca.id 
		LEFT JOIN claim_batch cb on cb.id = cbd.claim_batch_id 
		WHERE 
		c.id = ? --73635 
		ORDER BY 
		cas.id DESC
	`
	log.Printf("Query: %s\n", query)

	rows, err := db.Query(query, requestDTO.Case.Id)
	if err != nil {
		log.Println("Error executing query: ", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		responseDTO := models.NewDTO()
		err := rows.Scan(
			&responseDTO.Case.Id,
			&responseDTO.Case.CaseId,
			&responseDTO.Case.CaseNo,
			&responseDTO.Case.AdmissionDate,
			&responseDTO.Case.DischargeDate,
			&responseDTO.Case.CaseStatusId,
			&responseDTO.Case.DoctorName,
			&responseDTO.Case.SubMedicalServiceId,
			&responseDTO.CaseMonitoring.Id,
			&responseDTO.SubMedicalService.Name,
			&responseDTO.MedicalService.Id,
			&responseDTO.MedicalService.Name,
			&responseDTO.Case.RegistrationDate,
			&responseDTO.Case.InitialDiagnoseIcdId,
			&responseDTO.Case.InitialDiagnoseIcd2Id,
			&responseDTO.Case.InitialDiagnoseIcd3Id,
			&responseDTO.Case.InitialDiagnoseIcd4Id,
			&responseDTO.Case.InitialDiagnoseIcd5Id,
			&responseDTO.Case.FinalDiagnoseIcd1Id,
			&responseDTO.Case.FinalDiagnoseIcd2Id,
			&responseDTO.Case.FinalDiagnoseIcd3Id,
			&responseDTO.Case.FinalDiagnoseIcd4Id,
			&responseDTO.Case.FinalDiagnoseIcd5Id,
			&responseDTO.Case.PlanId,
			&responseDTO.Case.Reason,
			&responseDTO.Case.CreateBy,
			&responseDTO.Case.CreateDate,
			&responseDTO.Case.Remarks,
			&responseDTO.ClaimBatch.InvoiceNumber,
			&responseDTO.Claim.ClaimNo,
			&responseDTO.Claim.ProviderInvoiceNo,
			&responseDTO.PlanMaster.Code,
			&responseDTO.CaseAssessment.MedicNo,
			&responseDTO.RoomClass.Name,
			&responseDTO.CaseAssessment.RoomPrice,
			&responseDTO.Case.IsHighPlan,
			&responseDTO.Beneficiary.Id,
			&responseDTO.Beneficiary.ClientCardNo,
			&responseDTO.Beneficiary.ClientMemberId,
			&responseDTO.Beneficiary.MemberName,
			&responseDTO.Beneficiary.JoinDate,
			&responseDTO.Beneficiary.Birthdate,
			&responseDTO.Policy.Id,
			&responseDTO.Policy.PolicyNo,
			&responseDTO.IndPolicy.PolicyNo,
			&responseDTO.Policy.PolicyHolder,
			&responseDTO.Policy.StartDate,
			&responseDTO.Policy.EndDate,
			&responseDTO.Policy.PolicyInformation,
			&responseDTO.Corporate.Id,
			&responseDTO.Corporate.CorporateName,
			&responseDTO.Corporate.CorporateCode,
			&responseDTO.Payer.Id,
			&responseDTO.Payer.PayerName,
			&responseDTO.Payer.PayerCode,
			&responseDTO.Provider.Id,
			&responseDTO.Provider.Name,
			&responseDTO.Provider.Code,
			&responseDTO.ClaimType.Id,
			&responseDTO.ClaimType.Name,
			&responseDTO.ClaimType.Description,
		)
		if err != nil {
			log.Println("Error scanning row: ", err)
			return nil, err
		}
		responsesDTO = append(responsesDTO, responseDTO)
	}

	if err = rows.Err(); err != nil {
		log.Println("Error iterating rows: ", err)
		return nil, err
	}

	log.Printf("Read billing case information by case id: %+v\n", responsesDTO)

	return responsesDTO, nil
}
