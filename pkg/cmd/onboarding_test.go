// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/MercuryTechnologies/mercury-cli/internal/mocktest"
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
)

func TestOnboardingApply(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"onboarding", "apply",
			"--application-kind", "businessBanking",
			"--onboarding-data", "{beneficialOwners: [{address1: address1, address2: address2, citizenshipStatus: USCitizen, city: city, country: country, dateOfBirth: '2016-07-22', email: email, firstName: x, identificationBlob: identificationBlob, identificationType: Passport, isPep: IsPep, jobTitle: ChiefExecutiveOfficer, lastName: x, otherJobTitle: otherJobTitle, percentOwnership: 0, phoneNumber: phoneNumber, postalCode: postalCode, region: region, socialProfileLinks: [x], state: state, vestingStartDate: '2016-07-22'}], partner: x, about: {countriesOfOperations: [string], countryOfOperation: countryOfOperation, description: description, industry: industry, legalBusinessName: legalBusinessName, website: website}, applicationType: PendingEINApplication, businessContactDetails: {address1: address1, address2: address2, city: city, country: country, phoneNumber: phoneNumber, postalCode: postalCode, state: state}, businessLegalAddress: {address1: address1, address2: address2, city: city, country: country, postalCode: postalCode, region: region}, businessPhysicalAddress: {address1: address1, address2: address2, city: city, country: country, postalCode: postalCode, region: region}, formationDetails: {companyOriginCountry: companyOriginCountry, companyStructure: CCorp, einDocumentFileBlob: einDocumentFileBlob, eINDocumentFileBlob: eINDocumentFileBlob, federalEin: 12-3456789, foreignBusinessNumber: x, formationDocumentFileBlob: 12-3456789, formationDocumentType: ArticlesOfIncorporation}, founderVesting: {vestingPeriod: fourYears, vestingPeriodCliff: oneYear}, inviteEmail: inviteEmail, webhookURL: webhookURL}",
			"--client", "mcp",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(onboardingApply)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"onboarding", "apply",
			"--application-kind", "businessBanking",
			"--onboarding-data.beneficial-owners", "[{address1: address1, address2: address2, citizenshipStatus: USCitizen, city: city, country: country, dateOfBirth: '2016-07-22', email: email, firstName: x, identificationBlob: identificationBlob, identificationType: Passport, isPep: IsPep, jobTitle: ChiefExecutiveOfficer, lastName: x, otherJobTitle: otherJobTitle, percentOwnership: 0, phoneNumber: phoneNumber, postalCode: postalCode, region: region, socialProfileLinks: [x], state: state, vestingStartDate: '2016-07-22'}]",
			"--onboarding-data.partner", "x",
			"--onboarding-data.about", "{countriesOfOperations: [string], countryOfOperation: countryOfOperation, description: description, industry: industry, legalBusinessName: legalBusinessName, website: website}",
			"--onboarding-data.application-type", "PendingEINApplication",
			"--onboarding-data.business-contact-details", "{address1: address1, address2: address2, city: city, country: country, phoneNumber: phoneNumber, postalCode: postalCode, state: state}",
			"--onboarding-data.business-legal-address", "{address1: address1, address2: address2, city: city, country: country, postalCode: postalCode, region: region}",
			"--onboarding-data.business-physical-address", "{address1: address1, address2: address2, city: city, country: country, postalCode: postalCode, region: region}",
			"--onboarding-data.formation-details", "{companyOriginCountry: companyOriginCountry, companyStructure: CCorp, einDocumentFileBlob: einDocumentFileBlob, eINDocumentFileBlob: eINDocumentFileBlob, federalEin: 12-3456789, foreignBusinessNumber: x, formationDocumentFileBlob: 12-3456789, formationDocumentType: ArticlesOfIncorporation}",
			"--onboarding-data.founder-vesting", "{vestingPeriod: fourYears, vestingPeriodCliff: oneYear}",
			"--onboarding-data.invite-email", "inviteEmail",
			"--onboarding-data.webhook-url", "webhookURL",
			"--client", "mcp",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"applicationKind: businessBanking\n" +
			"onboardingData:\n" +
			"  beneficialOwners:\n" +
			"    - address1: address1\n" +
			"      address2: address2\n" +
			"      citizenshipStatus: USCitizen\n" +
			"      city: city\n" +
			"      country: country\n" +
			"      dateOfBirth: '2016-07-22'\n" +
			"      email: email\n" +
			"      firstName: x\n" +
			"      identificationBlob: identificationBlob\n" +
			"      identificationType: Passport\n" +
			"      isPep: IsPep\n" +
			"      jobTitle: ChiefExecutiveOfficer\n" +
			"      lastName: x\n" +
			"      otherJobTitle: otherJobTitle\n" +
			"      percentOwnership: 0\n" +
			"      phoneNumber: phoneNumber\n" +
			"      postalCode: postalCode\n" +
			"      region: region\n" +
			"      socialProfileLinks:\n" +
			"        - x\n" +
			"      state: state\n" +
			"      vestingStartDate: '2016-07-22'\n" +
			"  partner: x\n" +
			"  about:\n" +
			"    countriesOfOperations:\n" +
			"      - string\n" +
			"    countryOfOperation: countryOfOperation\n" +
			"    description: description\n" +
			"    industry: industry\n" +
			"    legalBusinessName: legalBusinessName\n" +
			"    website: website\n" +
			"  applicationType: PendingEINApplication\n" +
			"  businessContactDetails:\n" +
			"    address1: address1\n" +
			"    address2: address2\n" +
			"    city: city\n" +
			"    country: country\n" +
			"    phoneNumber: phoneNumber\n" +
			"    postalCode: postalCode\n" +
			"    state: state\n" +
			"  businessLegalAddress:\n" +
			"    address1: address1\n" +
			"    address2: address2\n" +
			"    city: city\n" +
			"    country: country\n" +
			"    postalCode: postalCode\n" +
			"    region: region\n" +
			"  businessPhysicalAddress:\n" +
			"    address1: address1\n" +
			"    address2: address2\n" +
			"    city: city\n" +
			"    country: country\n" +
			"    postalCode: postalCode\n" +
			"    region: region\n" +
			"  formationDetails:\n" +
			"    companyOriginCountry: companyOriginCountry\n" +
			"    companyStructure: CCorp\n" +
			"    einDocumentFileBlob: einDocumentFileBlob\n" +
			"    eINDocumentFileBlob: eINDocumentFileBlob\n" +
			"    federalEin: 12-3456789\n" +
			"    foreignBusinessNumber: x\n" +
			"    formationDocumentFileBlob: 12-3456789\n" +
			"    formationDocumentType: ArticlesOfIncorporation\n" +
			"  founderVesting:\n" +
			"    vestingPeriod: fourYears\n" +
			"    vestingPeriodCliff: oneYear\n" +
			"  inviteEmail: inviteEmail\n" +
			"  webhookURL: webhookURL\n" +
			"client: mcp\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"onboarding", "apply",
		)
	})
}
