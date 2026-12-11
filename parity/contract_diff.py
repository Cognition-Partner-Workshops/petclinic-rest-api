#!/usr/bin/env python3
"""Black-box contract recorder/differ for the PetClinic REST API (Java vs Go).

record: replays an ordered, stateful list of HTTP cases against a freshly started
        service (open instance + Basic-auth instance) and stores normalised results.
diff:   compares two recordings and writes a Markdown parity table.

Stdlib only, so it runs anywhere python3 exists.
"""
import argparse
import base64
import json
import re
import sys
import urllib.error
import urllib.request

ADMIN = ("admin", "admin")
OWNER_ONLY = ("owneronly", "pw")
# Users created through POST /api/users store the password verbatim (the Java app does not hash it), so to get a
# user that can log in we send an already-BCrypt-hashed password ("pw").
PW_BCRYPT = "$2a$10$9.K7vzaGAEyTLUt3reHWme1tXiaspQaIcEi9F91/qRzYtUXVrqVUe"
ORIGIN = {"Origin": "http://example.com"}

OWNER = {"firstName": "Ann", "lastName": "Lee", "address": "1 Main St", "city": "Springfield", "telephone": "5551234567"}
PET = {"name": "Rex", "birthDate": "2020-01-01", "type": {"id": 2, "name": "dog"}}

# (id, method, path, body, auth, target) — target "open" = security disabled, "secure" = Basic auth enabled.
# Ids below assume a fresh DB seeded from db/h2/data.sql (owners 1-10, pets 1-13, visits 1-4, vets 1-6,
# specialties 1-3, types 1-6), so newly created rows get 11 / 14 / 5 / 7 / 4 / 7.
CASES = [
    # ---- read seeded data
    ("owners.list", "GET", "/api/owners", None, None, "open"),
    ("owners.list.byLastName", "GET", "/api/owners?lastName=Davis", None, None, "open"),
    ("owners.list.byLastNamePrefix", "GET", "/api/owners?lastName=Da", None, None, "open"),
    ("owners.list.byLastName.none", "GET", "/api/owners?lastName=zzz", None, None, "open"),
    ("owners.get", "GET", "/api/owners/1", None, None, "open"),
    ("owners.get.multiPets", "GET", "/api/owners/3", None, None, "open"),
    ("owners.get.404", "GET", "/api/owners/999", None, None, "open"),
    ("owners.get.badId", "GET", "/api/owners/abc", None, None, "open"),
    ("owners.pet.get", "GET", "/api/owners/6/pets/7", None, None, "open"),
    ("owners.pet.get.notOwned", "GET", "/api/owners/1/pets/2", None, None, "open"),
    ("owners.pet.get.ownerMissing", "GET", "/api/owners/999/pets/1", None, None, "open"),
    ("pets.list", "GET", "/api/pets", None, None, "open"),
    ("pets.get", "GET", "/api/pets/7", None, None, "open"),
    ("pets.get.404", "GET", "/api/pets/999", None, None, "open"),
    ("visits.list", "GET", "/api/visits", None, None, "open"),
    ("visits.get", "GET", "/api/visits/1", None, None, "open"),
    ("visits.get.404", "GET", "/api/visits/999", None, None, "open"),
    ("vets.list", "GET", "/api/vets", None, None, "open"),
    ("vets.get", "GET", "/api/vets/3", None, None, "open"),
    ("vets.get.404", "GET", "/api/vets/999", None, None, "open"),
    ("specialties.list", "GET", "/api/specialties", None, None, "open"),
    ("specialties.get", "GET", "/api/specialties/1", None, None, "open"),
    ("specialties.get.404", "GET", "/api/specialties/999", None, None, "open"),
    ("pettypes.list", "GET", "/api/pettypes", None, None, "open"),
    ("pettypes.get", "GET", "/api/pettypes/1", None, None, "open"),
    ("pettypes.get.404", "GET", "/api/pettypes/999", None, None, "open"),
    ("owners.list.emptyLastName", "GET", "/api/owners?lastName=", None, None, "open"),
    ("cors.simple", "GET", "/api/pettypes/1", None, None, "open", ORIGIN),
    ("cors.preflight", "OPTIONS", "/api/owners", None, None, "open", dict(ORIGIN, **{"Access-Control-Request-Method": "POST"})),
    ("cors.preflight.headers", "OPTIONS", "/api/pettypes", None, None, "open", dict(ORIGIN, **{"Access-Control-Request-Method": "POST", "Access-Control-Request-Headers": "content-type"})),
    ("cors.preflight.badId", "OPTIONS", "/api/owners/abc", None, None, "open", dict(ORIGIN, **{"Access-Control-Request-Method": "GET"})),
    ("cors.preflight.methodNotMapped", "OPTIONS", "/api/owners", None, None, "open", dict(ORIGIN, **{"Access-Control-Request-Method": "PATCH"})),
    ("cors.preflight.unknownRoute", "OPTIONS", "/api/nope", None, None, "open", dict(ORIGIN, **{"Access-Control-Request-Method": "GET"})),
    ("cors.preflight.actuator", "OPTIONS", "/actuator/health", None, None, "open", dict(ORIGIN, **{"Access-Control-Request-Method": "GET"})),
    ("method.notAllowed", "PATCH", "/api/owners/1", {"city": "x"}, None, "open"),
    ("failing.oops", "GET", "/api/oops", None, None, "open"),
    ("unknown.route", "GET", "/api/nope", None, None, "open"),
    # ---- owners write
    ("owners.add", "POST", "/api/owners", OWNER, None, "open"),
    ("owners.add.invalid", "POST", "/api/owners", {"firstName": "", "lastName": "X1", "address": "a", "city": "c", "telephone": "abc"}, None, "open"),
    ("owners.add.missing", "POST", "/api/owners", {"firstName": "Ann"}, None, "open"),
    ("owners.add.tooLong", "POST", "/api/owners", dict(OWNER, city="C" * 81), None, "open"),
    ("owners.add.malformed", "POST", "/api/owners", "{bad", None, "open"),
    ("owners.add.empty", "POST", "/api/owners", "", None, "open"),
    ("owners.add.wrongMediaType", "POST", "/api/owners", OWNER, None, "open", {"Content-Type": "text/plain"}),
    ("owners.add.numericTelephone", "POST", "/api/owners", dict(OWNER, firstName="Num", telephone=6085551111), None, "open"),
    ("owners.add.numericName", "POST", "/api/owners", dict(OWNER, firstName=123), None, "open"),
    ("owners.add.shortTelephone", "POST", "/api/owners", dict(OWNER, firstName="Short", telephone="123"), None, "open"),
    ("owners.add.extraId", "POST", "/api/owners", dict(OWNER, id=500, firstName="Bob"), None, "open"),
    ("owners.update", "PUT", "/api/owners/11", dict(OWNER, city="Shelbyville"), None, "open"),
    ("owners.update.404", "PUT", "/api/owners/999", OWNER, None, "open"),
    ("owners.update.invalid", "PUT", "/api/owners/11", dict(OWNER, telephone="12ab"), None, "open"),
    ("owners.update.shortTelephone", "PUT", "/api/owners/11", dict(OWNER, telephone="123"), None, "open"),
    ("owners.get.afterUpdate", "GET", "/api/owners/11", None, None, "open"),
    # ---- pets via owner
    ("owners.pet.add", "POST", "/api/owners/11/pets", PET, None, "open"),
    ("owners.pet.add.ownerMissing", "POST", "/api/owners/999/pets", PET, None, "open"),
    ("owners.pet.add.future", "POST", "/api/owners/11/pets", dict(PET, birthDate="2999-01-01"), None, "open"),
    ("owners.pet.add.tooOld", "POST", "/api/owners/11/pets", dict(PET, birthDate="1900-01-01"), None, "open"),
    ("owners.pet.add.missingType", "POST", "/api/owners/11/pets", {"name": "Rex", "birthDate": "2020-01-01"}, None, "open"),
    ("owners.pet.add.badDate", "POST", "/api/owners/11/pets", dict(PET, birthDate="not-a-date"), None, "open"),
    ("owners.pet.add.unknownType", "POST", "/api/owners/11/pets", dict(PET, type={"id": 999, "name": "dragon"}), None, "open"),
    ("owners.pet.add.typeNoName", "POST", "/api/owners/11/pets", dict(PET, type={"id": 2}), None, "open"),
    ("owners.pet.add.typeNameMismatch", "POST", "/api/owners/11/pets", dict(PET, name="Mismatch", type={"id": 3, "name": "dragon"}), None, "open"),
    ("owners.pet.add.longName", "POST", "/api/owners/11/pets", dict(PET, name="N" * 31), None, "open"),
    ("owners.pet.add.emptyName", "POST", "/api/owners/11/pets", dict(PET, name=""), None, "open"),
    ("owners.pet.add.typeIdAsString", "POST", "/api/owners/11/pets", dict(PET, name="Stringy", type={"id": "2", "name": "dog"}), None, "open"),
    ("owners.pet.update", "PUT", "/api/owners/11/pets/14", dict(PET, name="Rexy", type={"id": 1, "name": "cat"}), None, "open"),
    ("owners.pet.update.petMissing", "PUT", "/api/owners/11/pets/999", PET, None, "open"),
    ("owners.pet.update.ownerMissing", "PUT", "/api/owners/999/pets/14", PET, None, "open"),
    ("owners.pet.update.invalid", "PUT", "/api/owners/11/pets/14", dict(PET, birthDate="2999-01-01"), None, "open"),
    ("owners.pet.update.emptyName", "PUT", "/api/owners/11/pets/14", dict(PET, name=""), None, "open"),
    ("owners.pet.get.new", "GET", "/api/owners/11/pets/14", None, None, "open"),
    # ---- visits
    ("owners.visit.add", "POST", "/api/owners/11/pets/14/visits", {"date": "2024-01-01", "description": "checkup"}, None, "open"),
    ("owners.visit.add.later", "POST", "/api/owners/11/pets/14/visits", {"date": "2024-06-01", "description": "vaccine"}, None, "open"),
    ("owners.visit.add.petMissing", "POST", "/api/owners/11/pets/999/visits", {"date": "2024-01-01", "description": "x"}, None, "open"),
    ("owners.visit.add.noDate", "POST", "/api/owners/11/pets/14/visits", {"description": "no date"}, None, "open"),
    ("owners.visit.add.invalid", "POST", "/api/owners/11/pets/14/visits", {"date": "2024-01-01", "description": ""}, None, "open"),
    ("visits.add", "POST", "/api/visits", {"date": "2024-02-02", "description": "dental", "petId": 14}, None, "open"),
    ("visits.add.missingPetId", "POST", "/api/visits", {"date": "2024-02-02", "description": "dental"}, None, "open"),
    ("visits.add.petMissing", "POST", "/api/visits", {"date": "2024-02-02", "description": "dental", "petId": 999}, None, "open"),
    ("visits.add.invalid", "POST", "/api/visits", {"date": "2024-02-02", "description": "", "petId": 14}, None, "open"),
    ("visits.update", "PUT", "/api/visits/5", {"date": "2024-03-03", "description": "updated"}, None, "open"),
    ("visits.update.404", "PUT", "/api/visits/999", {"date": "2024-03-03", "description": "updated"}, None, "open"),
    ("visits.update.invalid", "PUT", "/api/visits/5", {"date": "2024-03-03", "description": ""}, None, "open"),
    ("visits.get.afterUpdate", "GET", "/api/visits/5", None, None, "open"),
    ("pets.get.withVisits", "GET", "/api/pets/14", None, None, "open"),
    ("pets.update", "PUT", "/api/pets/14", {"id": 14, "name": "Rex2", "birthDate": "2019-05-05", "type": {"id": 2, "name": "dog"}, "visits": []}, None, "open"),
    ("pets.update.minimal", "PUT", "/api/pets/14", {"name": "Rex3", "birthDate": "2019-05-05", "type": {"id": 2, "name": "dog"}}, None, "open"),
    ("pets.update.404", "PUT", "/api/pets/999", {"id": 999, "name": "X", "birthDate": "2019-05-05", "type": {"id": 2, "name": "dog"}, "visits": []}, None, "open"),
    ("pets.update.invalid", "PUT", "/api/pets/14", {"id": 14, "name": "Rex2", "birthDate": "2999-05-05", "type": {"id": 2, "name": "dog"}, "visits": []}, None, "open"),
    ("pets.update.emptyName", "PUT", "/api/pets/14", {"name": "", "birthDate": "2019-05-05", "type": {"id": 2, "name": "dog"}}, None, "open"),
    ("pets.get.afterUpdate", "GET", "/api/pets/14", None, None, "open"),
    ("visits.delete", "DELETE", "/api/visits/7", None, None, "open"),
    ("visits.delete.404", "DELETE", "/api/visits/999", None, None, "open"),
    ("visits.list.afterWrites", "GET", "/api/visits", None, None, "open"),
    # ---- pet types
    ("pettypes.add", "POST", "/api/pettypes", {"name": "ferret"}, None, "open"),
    ("pettypes.add.invalid", "POST", "/api/pettypes", {"name": ""}, None, "open"),
    ("pettypes.update", "PUT", "/api/pettypes/7", {"id": 7, "name": "rabbit"}, None, "open"),
    ("pettypes.update.noId", "PUT", "/api/pettypes/7", {"name": "rabbit2"}, None, "open"),
    ("pettypes.update.404", "PUT", "/api/pettypes/999", {"id": 999, "name": "x"}, None, "open"),
    ("pettypes.update.invalid", "PUT", "/api/pettypes/7", {"id": 7, "name": ""}, None, "open"),
    ("pettypes.list.afterWrites", "GET", "/api/pettypes", None, None, "open"),
    ("pettypes.delete", "DELETE", "/api/pettypes/7", None, None, "open"),
    ("pettypes.delete.404", "DELETE", "/api/pettypes/999", None, None, "open"),
    # ---- specialties
    ("specialties.add", "POST", "/api/specialties", {"name": "oncology"}, None, "open"),
    ("specialties.add.invalid", "POST", "/api/specialties", {"name": ""}, None, "open"),
    ("specialties.update", "PUT", "/api/specialties/4", {"id": 4, "name": "cardiology"}, None, "open"),
    ("specialties.update.404", "PUT", "/api/specialties/999", {"id": 999, "name": "x"}, None, "open"),
    ("specialties.update.invalid", "PUT", "/api/specialties/4", {"id": 4, "name": ""}, None, "open"),
    ("specialties.get.afterUpdate", "GET", "/api/specialties/4", None, None, "open"),
    # ---- vets
    ("vets.add", "POST", "/api/vets", {"firstName": "Ann", "lastName": "Vet", "specialties": [{"id": 2, "name": "surgery"}, {"id": 4, "name": "cardiology"}]}, None, "open"),
    ("vets.add.noSpecialties", "POST", "/api/vets", {"firstName": "Bob", "lastName": "Plain", "specialties": []}, None, "open"),
    ("vets.add.unknownSpecialty", "POST", "/api/vets", {"firstName": "Cid", "lastName": "Ghost", "specialties": [{"id": 99, "name": "astrology"}]}, None, "open"),
    ("vets.add.invalid", "POST", "/api/vets", {"firstName": "A1", "lastName": "", "specialties": []}, None, "open"),
    ("vets.update", "PUT", "/api/vets/7", {"firstName": "Ann", "lastName": "Vet-Smith", "specialties": [{"id": 1, "name": "radiology"}]}, None, "open"),
    ("vets.update.404", "PUT", "/api/vets/999", {"firstName": "Ann", "lastName": "Vet", "specialties": []}, None, "open"),
    ("vets.update.invalid", "PUT", "/api/vets/7", {"firstName": "", "lastName": "Vet", "specialties": []}, None, "open"),
    ("vets.get.afterUpdate", "GET", "/api/vets/7", None, None, "open"),
    ("specialties.delete.inUse", "DELETE", "/api/specialties/1", None, None, "open"),
    ("vets.get.afterSpecialtyDelete", "GET", "/api/vets/2", None, None, "open"),
    ("specialties.delete.404", "DELETE", "/api/specialties/999", None, None, "open"),
    ("vets.delete", "DELETE", "/api/vets/7", None, None, "open"),
    ("vets.delete.404", "DELETE", "/api/vets/999", None, None, "open"),
    ("vets.list.afterWrites", "GET", "/api/vets", None, None, "open"),
    # ---- cascading deletes
    ("pets.delete", "DELETE", "/api/pets/14", None, None, "open"),
    ("pets.get.afterDelete", "GET", "/api/pets/14", None, None, "open"),
    ("pets.delete.404", "DELETE", "/api/pets/999", None, None, "open"),
    ("owners.delete", "DELETE", "/api/owners/11", None, None, "open"),
    ("owners.delete.withPets", "DELETE", "/api/owners/6", None, None, "open"),
    ("visits.get.cascadeDeleted", "GET", "/api/visits/1", None, None, "open"),
    ("owners.delete.404", "DELETE", "/api/owners/999", None, None, "open"),
    ("pettypes.delete.inUse", "DELETE", "/api/pettypes/4", None, None, "open"),
    ("pets.get.cascadeDeletedByType", "GET", "/api/pets/6", None, None, "open"),
    ("owners.delete.exclusiveType", "DELETE", "/api/owners/2", None, None, "open"),
    ("pettypes.get.afterOwnerDelete", "GET", "/api/pettypes/6", None, None, "open"),
    ("owners.delete.sharedType", "DELETE", "/api/owners/1", None, None, "open"),
    ("pets.get.sameTypeOtherOwner", "GET", "/api/pets/13", None, None, "open"),
    ("owners.list.afterDeletes", "GET", "/api/owners", None, None, "open"),
    # ---- users
    ("users.add", "POST", "/api/users", {"username": "jdoe", "password": "secret", "enabled": True, "roles": [{"name": "OWNER_ADMIN"}]}, None, "open"),
    ("users.add.prefixedRole", "POST", "/api/users", {"username": "vetboss", "password": "secret", "enabled": True, "roles": [{"name": "ROLE_VET_ADMIN"}, {"name": "ADMIN"}]}, None, "open"),
    ("users.add.duplicate", "POST", "/api/users", {"username": "jdoe", "password": "other", "enabled": True, "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    ("users.add.noEnabled", "POST", "/api/users", {"username": "noenabled", "password": "secret", "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    ("users.add.emptyRoleName", "POST", "/api/users", {"username": "badrole", "password": "secret", "roles": [{"name": ""}]}, None, "open"),
    ("users.add.noRoles", "POST", "/api/users", {"username": "noroles", "password": "secret", "enabled": True}, None, "open"),
    ("users.add.missingUsername", "POST", "/api/users", {"password": "secret", "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    # ---- Basic auth + roles (secure instance)
    ("auth.none", "GET", "/api/vets", None, None, "secure"),
    ("auth.wrongPassword", "GET", "/api/vets", None, ("admin", "nope"), "secure"),
    ("auth.admin.vets", "GET", "/api/vets", None, ADMIN, "secure"),
    ("auth.admin.owners", "GET", "/api/owners/1", None, ADMIN, "secure"),
    ("auth.admin.createOwnerOnlyUser", "POST", "/api/users", {"username": "owneronly", "password": PW_BCRYPT, "enabled": True, "roles": [{"name": "OWNER_ADMIN"}]}, ADMIN, "secure"),
    ("auth.ownerAdmin.owners", "GET", "/api/owners/1", None, OWNER_ONLY, "secure"),
    ("auth.ownerAdmin.pettypes", "GET", "/api/pettypes", None, OWNER_ONLY, "secure"),
    ("auth.ownerAdmin.vets.forbidden", "GET", "/api/vets", None, OWNER_ONLY, "secure"),
    ("auth.ownerAdmin.addPetType.forbidden", "POST", "/api/pettypes", {"name": "x"}, OWNER_ONLY, "secure"),
    ("auth.ownerAdmin.addUser.forbidden", "POST", "/api/users", {"username": "x", "password": "x", "roles": [{"name": "ADMIN"}]}, OWNER_ONLY, "secure"),
    ("auth.admin.createDisabledUser", "POST", "/api/users", {"username": "disabled", "password": PW_BCRYPT, "enabled": False, "roles": [{"name": "VET_ADMIN"}]}, ADMIN, "secure"),
    ("auth.disabledUser", "GET", "/api/vets", None, ("disabled", "pw"), "secure"),
    ("auth.admin.createPlainPasswordUser", "POST", "/api/users", {"username": "plain", "password": "pw", "enabled": True, "roles": [{"name": "VET_ADMIN"}]}, ADMIN, "secure"),
    ("auth.plainPasswordUser", "GET", "/api/vets", None, ("plain", "pw"), "secure"),
    ("auth.none.unknownRoute", "GET", "/api/nope", None, None, "secure"),
    # ---- added in Phase 4: edge cases found while building the Go service (run last so earlier ids are unchanged)
    ("auth.none.health", "GET", "/actuator/health", None, None, "secure"),
    ("auth.badBase64", "GET", "/api/vets", None, None, "secure", {"Authorization": "Basic !!!"}),
    ("auth.lowercaseScheme", "GET", "/api/vets", None, None, "secure", {"Authorization": "basic " + base64.b64encode(b"admin:admin").decode()}),
    ("auth.ownerAdmin.invalidBodyOnVetEndpoint", "POST", "/api/vets", {}, OWNER_ONLY, "secure"),
    ("auth.ownerAdmin.badIdOnVetEndpoint", "GET", "/api/vets/abc", None, OWNER_ONLY, "secure"),
    ("auth.ownerAdmin.negativeIdOnVetEndpoint", "GET", "/api/vets/-1", None, OWNER_ONLY, "secure"),
    ("health", "GET", "/actuator/health", None, None, "open"),
    ("health.noAccept", "GET", "/actuator/health", None, None, "open", {"Accept": None}),
    ("health.liveness", "GET", "/actuator/health/liveness", None, None, "open"),
    ("health.unknownGroup", "GET", "/actuator/health/nope", None, None, "open"),
    ("head.request", "HEAD", "/api/pettypes", None, None, "open"),
    ("options.plain", "OPTIONS", "/api/pettypes", None, None, "open"),
    ("owners.get.negativeId", "GET", "/api/owners/-1", None, None, "open"),
    ("owners.get.overflowId", "GET", "/api/owners/99999999999", None, None, "open"),
    ("owners.get.plusSign", "GET", "/api/owners/+3", None, None, "open"),
    ("owners.add.trailingGarbage", "POST", "/api/owners", json.dumps(OWNER) + " trailing", None, "open"),
    ("owners.add.nullBody", "POST", "/api/owners", "null", None, "open"),
    ("owners.add.arrayBody", "POST", "/api/owners", "[]", None, "open"),
    ("owners.add.objectTelephone", "POST", "/api/owners", dict(OWNER, telephone={}), None, "open"),
    ("owners.add.booleanTelephone", "POST", "/api/owners", dict(OWNER, telephone=True), None, "open"),
    ("owners.add.floatTelephone", "POST", "/api/owners", dict(OWNER, telephone=1.5), None, "open"),
    ("owners.add.uppercaseKey", "POST", "/api/owners", {"FIRSTNAME": "Ann", "lastName": "Lee", "address": "a", "city": "c", "telephone": "5551234567"}, None, "open"),
    ("owners.add.noContentType", "POST", "/api/owners", OWNER, None, "open", {"Content-Type": None}),
    ("owners.add.charset", "POST", "/api/owners", dict(OWNER, firstName="Charset"), None, "open", {"Content-Type": "application/json;charset=UTF-8"}),
    ("owners.add.unicodeName", "POST", "/api/owners", dict(OWNER, firstName="Zoë", lastName="O'Neil-Smith"), None, "open"),
    ("owners.pet.add.dateTime", "POST", "/api/owners/3/pets", dict(PET, name="DateTime", birthDate="2020-01-01T10:00:00"), None, "open"),
    ("owners.pet.add.dateArray", "POST", "/api/owners/3/pets", dict(PET, name="DateArray", birthDate=[2020, 1, 1]), None, "open"),
    ("owners.pet.add.emptyDate", "POST", "/api/owners/3/pets", dict(PET, birthDate=""), None, "open"),
    ("owners.pet.add.floatTypeId", "POST", "/api/owners/3/pets", dict(PET, name="Floaty", type={"id": 2.7, "name": "dog"}), None, "open"),
    ("owners.pet.add.emptyTypeId", "POST", "/api/owners/3/pets", dict(PET, type={"id": "", "name": "dog"}), None, "open"),
    ("owners.pet.add.negativeTypeId", "POST", "/api/owners/3/pets", dict(PET, type={"id": -1, "name": "dog"}), None, "open"),
    ("owners.pet.add.typeAsString", "POST", "/api/owners/3/pets", dict(PET, type="dog"), None, "open"),
    ("pets.update.invalidVisits", "PUT", "/api/pets/3", dict(PET, name="Rosy", visits=[{"description": ""}]), None, "open"),
    ("pettypes.update.negativeId", "PUT", "/api/pettypes/2", {"id": -1, "name": "dog"}, None, "open"),
    ("visits.add.negativePetId", "POST", "/api/visits", {"date": "2024-01-01", "description": "x", "petId": -1}, None, "open"),
    ("visits.add.negativeId", "POST", "/api/visits", {"id": -1, "date": "2024-01-01", "description": "x", "petId": 7}, None, "open"),
    ("visits.add.existingId", "POST", "/api/visits", {"id": 1, "date": "2024-01-01", "description": "overwritten", "petId": 7}, None, "open"),
    ("visits.get.afterMerge", "GET", "/api/visits/1", None, None, "open"),
    ("visits.add.existingIdMissingPet", "POST", "/api/visits", {"id": 2, "date": "2024-01-01", "description": "x", "petId": 999}, None, "open"),
    ("visits.add.unknownId", "POST", "/api/visits", {"id": 999, "date": "2024-01-01", "description": "x", "petId": 7}, None, "open"),
    ("specialties.add.existingId", "POST", "/api/specialties", {"id": 2, "name": "surgery"}, None, "open"),
    ("specialties.add.unknownId", "POST", "/api/specialties", {"id": 999, "name": "x"}, None, "open"),
    ("specialties.add.negativeId", "POST", "/api/specialties", {"id": -1, "name": "x"}, None, "open"),
    ("vets.add.existingId", "POST", "/api/vets", {"id": 3, "firstName": "Linda", "lastName": "Douglas", "specialties": [{"name": "surgery"}]}, None, "open"),
    ("vets.get.afterMerge", "GET", "/api/vets/3", None, None, "open"),
    ("vets.add.unknownId", "POST", "/api/vets", {"id": 999, "firstName": "No", "lastName": "Body", "specialties": []}, None, "open"),
    ("vets.add.missingSpecialties", "POST", "/api/vets", {"firstName": "No", "lastName": "Specs"}, None, "open"),
    ("vets.add.nullSpecialty", "POST", "/api/vets", {"firstName": "Null", "lastName": "Spec", "specialties": [None]}, None, "open"),
    ("vets.update.specialtyNoName", "PUT", "/api/vets/3", {"firstName": "Linda", "lastName": "Douglas", "specialties": [{"id": 1}]}, None, "open"),
    ("users.add.longUsername", "POST", "/api/users", {"username": "u" * 21, "password": "x", "enabled": True, "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    ("users.add.longRole", "POST", "/api/users", {"username": "longrole", "password": "x", "enabled": True, "roles": [{"name": "R" * 16}]}, None, "open"),
    ("users.add.emptyPassword", "POST", "/api/users", {"username": "emptypw", "password": "", "enabled": True, "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    ("users.add.stringEnabled", "POST", "/api/users", {"username": "strbool", "password": "x", "enabled": "true", "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    ("users.add.intEnabled", "POST", "/api/users", {"username": "intbool", "password": "x", "enabled": 1, "roles": [{"name": "VET_ADMIN"}]}, None, "open"),
    ("users.add.nullRole", "POST", "/api/users", {"username": "nullrole", "password": "x", "enabled": True, "roles": [None]}, None, "open"),
    ("users.add.duplicateRoleInRequest", "POST", "/api/users", {"username": "duprole", "password": "x", "enabled": True, "roles": [{"name": "VET_ADMIN"}, {"name": "VET_ADMIN"}]}, None, "open"),
    # a visit without a date next to a dated one makes Java's visit sort throw; these run last because they break list reads
    ("nullDate.visit.dated", "POST", "/api/owners/3/pets/3/visits", {"date": "2024-01-01", "description": "dated"}, None, "open"),
    ("nullDate.visit.undated", "POST", "/api/owners/3/pets/3/visits", {"description": "undated"}, None, "open"),
    ("nullDate.owners.get", "GET", "/api/owners/3", None, None, "open"),
    ("nullDate.owners.update", "PUT", "/api/owners/3", {"firstName": "Eduardo", "lastName": "Rodriquez", "address": "2693 Commerce St.", "city": "McFarland", "telephone": "6085558763"}, None, "open"),
    ("nullDate.owners.pet.get", "GET", "/api/owners/3/pets/3", None, None, "open"),
    ("nullDate.owners.pet.update", "PUT", "/api/owners/3/pets/3", dict(PET, name="Rosy"), None, "open"),
    ("nullDate.pets.update", "PUT", "/api/pets/3", dict(PET, name="Rosy"), None, "open"),
    ("nullDate.owners.list", "GET", "/api/owners", None, None, "open"),
    ("nullDate.pets.list", "GET", "/api/pets", None, None, "open"),
    ("nullDate.visits.list", "GET", "/api/visits", None, None, "open"),
]

HEADERS_KEPT = ("content-type", "location", "www-authenticate", "access-control-allow-origin",
                "access-control-expose-headers", "access-control-allow-methods", "access-control-allow-headers",
                "access-control-max-age", "vary", "allow",
                "x-content-type-options", "x-xss-protection", "cache-control", "pragma", "expires", "x-frame-options")
SECURITY_HEADERS = ("x-content-type-options", "x-xss-protection", "cache-control", "pragma", "expires", "x-frame-options")
TS_RE = re.compile(r"^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$")


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *a, **k):
        return None


OPENER = urllib.request.build_opener(NoRedirect)


def call(base, method, path, body, auth, extra=None):
    data = None
    headers = {"Accept": "application/json"}
    if body is not None:
        data = body.encode() if isinstance(body, str) else json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    for k, v in (extra or {}).items():
        if v is None:
            headers.pop(k, None)
        else:
            headers[k] = v
    if auth:
        headers["Authorization"] = "Basic " + base64.b64encode(f"{auth[0]}:{auth[1]}".encode()).decode()
    req = urllib.request.Request(base + path, data=data, method=method, headers=headers)
    try:
        resp = OPENER.open(req, timeout=10)
        status, hdrs, raw = resp.status, resp.headers, resp.read()
    except urllib.error.HTTPError as e:
        status, hdrs, raw = e.code, e.headers, e.read()
    kept = {}
    for k in {k.lower() for k in hdrs.keys()} & set(HEADERS_KEPT):
        kept[k] = ", ".join(hdrs.get_all(k))
    if "allow" in kept:
        # Spring builds the plain-OPTIONS Allow list from a hash set, so its order changes between JVM runs.
        kept["allow"] = ", ".join(sorted(m.strip() for m in kept["allow"].split(",")))
    return status, kept, raw


def normalise(obj, base, top=True):
    """Mask values that legitimately differ per run/host: timestamps and absolute URLs.

    Top-level collections are sorted by id: the Java repositories issue no ORDER BY, so their order is whatever the
    database returns (on PostgreSQL an UPDATE moves a row to the end). Nested collections keep their order because
    the Java entities sort them explicitly (pets by name, visits by date desc, specialties by name).
    User roles come from a HashSet in Java, so they are sorted too.
    """
    if isinstance(obj, dict):
        out = {}
        for k, v in obj.items():
            if k == "timestamp" and isinstance(v, str) and TS_RE.match(v):
                v = "<timestamp>"
            elif k == "type" and isinstance(v, str) and v.startswith("http"):
                v = re.sub(r"^https?://[^/]+", "<base>", v)
            out[k] = normalise(v, base, False)
        for k in ("schemaValidationErrors", "roles"):
            if isinstance(out.get(k), list):
                out[k] = sorted(out[k], key=lambda e: json.dumps(e, sort_keys=True))
        return out
    if isinstance(obj, list):
        items = [normalise(v, base, False) for v in obj]
        if top and all(isinstance(i, dict) and isinstance(i.get("id"), int) for i in items):
            items.sort(key=lambda i: i["id"])
        return items
    return obj


def record(args):
    results = []
    bases = {"open": args.base.rstrip("/"), "secure": (args.secure_base or args.base).rstrip("/")}
    for cid, method, path, body, auth, target, *extra in CASES:
        status, hdrs, raw = call(bases[target], method, path, body, auth, extra[0] if extra else None)
        ctype = hdrs.get("content-type", "").split(";")[0].strip()
        try:
            parsed = normalise(json.loads(raw), bases[target]) if raw else None
        except ValueError:
            parsed = raw.decode(errors="replace")
        results.append({"id": cid, "method": method, "path": path, "target": target,
                        "status": status, "contentType": ctype or None,
                        "location": hdrs.get("location"), "wwwAuthenticate": hdrs.get("www-authenticate"),
                        "cors": {k: v for k, v in hdrs.items() if k.startswith("access-control")} or None,
                        "vary": hdrs.get("vary"), "allow": hdrs.get("allow"),
                        "securityHeaders": {k: hdrs[k] for k in SECURITY_HEADERS if k in hdrs} or None,
                        "body": parsed})
        print(f"{status}  {method:6} {path:42} {cid}")
    with open(args.out, "w") as f:
        json.dump(results, f, indent=1, sort_keys=True)


def summarise(r):
    b = r["body"]
    if isinstance(b, dict) and "title" in b and "status" in b:
        return f"{r['status']} problem:{b['title']}"
    if isinstance(b, list):
        return f"{r['status']} [{len(b)}]"
    return f"{r['status']}" + (" body" if b else "")


def diff(args):
    a = {r["id"]: r for r in json.load(open(args.a))}
    b = {r["id"]: r for r in json.load(open(args.b))}
    rows, mismatches = [], 0
    for cid, method, path, *_ in CASES:
        ra, rb = a.get(cid), b.get(cid)
        if not ra or not rb:
            rows.append((cid, method, path, "missing", "missing", "MISSING", "case not recorded"))
            mismatches += 1
            continue
        notes = []
        for field in ("status", "contentType", "location", "wwwAuthenticate", "cors", "vary", "allow", "securityHeaders", "body"):
            if ra.get(field) != rb.get(field):
                notes.append(field)
        ok = not notes
        mismatches += 0 if ok else 1
        rows.append((cid, method, path, summarise(ra), summarise(rb), "MATCH" if ok else "DIFF", ", ".join(notes)))
    with open(args.report, "w") as f:
        f.write(f"| # | Case | Request | {args.label_a} | {args.label_b} | Result | Differs in |\n|---|---|---|---|---|---|---|\n")
        for i, (cid, method, path, sa, sb, res, n) in enumerate(rows, 1):
            f.write(f"| {i} | `{cid}` | `{method} {path}` | {sa} | {sb} | {res} | {n} |\n")
        f.write(f"\n**{len(rows) - mismatches}/{len(rows)} cases identical** (status, content type, Location, WWW-Authenticate, CORS and security headers, normalised JSON body).\n")
    print(f"{len(rows) - mismatches}/{len(rows)} identical")
    for cid, method, path, sa, sb, res, n in rows:
        if res != "MATCH":
            print(f"  DIFF {cid}: {n}\n    A={json.dumps(a.get(cid), sort_keys=True)[:600]}\n    B={json.dumps(b.get(cid), sort_keys=True)[:600]}")
    return 0 if mismatches == 0 else 1


def main():
    p = argparse.ArgumentParser()
    sub = p.add_subparsers(dest="cmd", required=True)
    r = sub.add_parser("record")
    r.add_argument("--base", required=True)
    r.add_argument("--secure-base")
    r.add_argument("--out", required=True)
    d = sub.add_parser("diff")
    d.add_argument("a")
    d.add_argument("b")
    d.add_argument("--label-a", default="Java")
    d.add_argument("--label-b", default="Go")
    d.add_argument("--report", required=True)
    args = p.parse_args()
    if args.cmd == "record":
        record(args)
        return 0
    return diff(args)


if __name__ == "__main__":
    sys.exit(main())
