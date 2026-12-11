| # | Case | Request | Java (H2) | Java (PostgreSQL) | Result | Differs in |
|---|---|---|---|---|---|---|
| 1 | `owners.list` | `GET /api/owners` | 200 [10] | 200 [10] | DIFF | body |
| 2 | `owners.list.byLastName` | `GET /api/owners?lastName=Davis` | 200 [2] | 200 [2] | DIFF | body |
| 3 | `owners.list.byLastNamePrefix` | `GET /api/owners?lastName=Da` | 200 [2] | 200 [2] | DIFF | body |
| 4 | `owners.list.byLastName.none` | `GET /api/owners?lastName=zzz` | 404 | 404 | MATCH |  |
| 5 | `owners.get` | `GET /api/owners/1` | 200 body | 200 body | DIFF | body |
| 6 | `owners.get.multiPets` | `GET /api/owners/3` | 200 body | 200 body | DIFF | body |
| 7 | `owners.get.404` | `GET /api/owners/999` | 404 | 404 | MATCH |  |
| 8 | `owners.get.badId` | `GET /api/owners/abc` | 500 problem:MethodArgumentTypeMismatchException | 500 problem:MethodArgumentTypeMismatchException | MATCH |  |
| 9 | `owners.pet.get` | `GET /api/owners/6/pets/7` | 200 body | 200 body | DIFF | body |
| 10 | `owners.pet.get.notOwned` | `GET /api/owners/1/pets/2` | 404 | 404 | MATCH |  |
| 11 | `owners.pet.get.ownerMissing` | `GET /api/owners/999/pets/1` | 404 | 404 | MATCH |  |
| 12 | `pets.list` | `GET /api/pets` | 200 [13] | 200 [13] | DIFF | body |
| 13 | `pets.get` | `GET /api/pets/7` | 200 body | 200 body | DIFF | body |
| 14 | `pets.get.404` | `GET /api/pets/999` | 404 | 404 | MATCH |  |
| 15 | `visits.list` | `GET /api/visits` | 200 [4] | 200 [4] | DIFF | body |
| 16 | `visits.get` | `GET /api/visits/1` | 200 body | 200 body | DIFF | body |
| 17 | `visits.get.404` | `GET /api/visits/999` | 404 | 404 | MATCH |  |
| 18 | `vets.list` | `GET /api/vets` | 200 [6] | 200 [6] | MATCH |  |
| 19 | `vets.get` | `GET /api/vets/3` | 200 body | 200 body | MATCH |  |
| 20 | `vets.get.404` | `GET /api/vets/999` | 404 | 404 | MATCH |  |
| 21 | `specialties.list` | `GET /api/specialties` | 200 [3] | 200 [3] | MATCH |  |
| 22 | `specialties.get` | `GET /api/specialties/1` | 200 body | 200 body | MATCH |  |
| 23 | `specialties.get.404` | `GET /api/specialties/999` | 404 | 404 | MATCH |  |
| 24 | `pettypes.list` | `GET /api/pettypes` | 200 [6] | 200 [6] | MATCH |  |
| 25 | `pettypes.get` | `GET /api/pettypes/1` | 200 body | 200 body | MATCH |  |
| 26 | `pettypes.get.404` | `GET /api/pettypes/999` | 404 | 404 | MATCH |  |
| 27 | `owners.list.emptyLastName` | `GET /api/owners?lastName=` | 200 [10] | 200 [10] | DIFF | body |
| 28 | `cors.simple` | `GET /api/pettypes/1` | 200 body | 200 body | MATCH |  |
| 29 | `cors.preflight` | `OPTIONS /api/owners` | 200 | 200 | MATCH |  |
| 30 | `method.notAllowed` | `PATCH /api/owners/1` | 500 problem:HttpRequestMethodNotSupportedException | 500 problem:HttpRequestMethodNotSupportedException | MATCH |  |
| 31 | `failing.oops` | `GET /api/oops` | 500 problem:NoResourceFoundException | 500 problem:NoResourceFoundException | MATCH |  |
| 32 | `unknown.route` | `GET /api/nope` | 500 problem:NoResourceFoundException | 500 problem:NoResourceFoundException | MATCH |  |
| 33 | `owners.add` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 34 | `owners.add.invalid` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 35 | `owners.add.missing` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 36 | `owners.add.tooLong` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 37 | `owners.add.malformed` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 38 | `owners.add.empty` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 39 | `owners.add.wrongMediaType` | `POST /api/owners` | 500 problem:HttpMediaTypeNotSupportedException | 500 problem:HttpMediaTypeNotSupportedException | MATCH |  |
| 40 | `owners.add.numericTelephone` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 41 | `owners.add.numericName` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 42 | `owners.add.shortTelephone` | `POST /api/owners` | 500 problem:ConstraintViolationException | 500 problem:ConstraintViolationException | MATCH |  |
| 43 | `owners.add.extraId` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 44 | `owners.update` | `PUT /api/owners/11` | 204 | 204 | MATCH |  |
| 45 | `owners.update.404` | `PUT /api/owners/999` | 404 | 404 | MATCH |  |
| 46 | `owners.update.invalid` | `PUT /api/owners/11` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 47 | `owners.update.shortTelephone` | `PUT /api/owners/11` | 500 problem:TransactionSystemException | 500 problem:TransactionSystemException | MATCH |  |
| 48 | `owners.get.afterUpdate` | `GET /api/owners/11` | 200 body | 200 body | MATCH |  |
| 49 | `owners.pet.add` | `POST /api/owners/11/pets` | 201 body | 201 body | MATCH |  |
| 50 | `owners.pet.add.ownerMissing` | `POST /api/owners/999/pets` | 404 | 404 | MATCH |  |
| 51 | `owners.pet.add.future` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 52 | `owners.pet.add.tooOld` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 53 | `owners.pet.add.missingType` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 54 | `owners.pet.add.badDate` | `POST /api/owners/11/pets` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 55 | `owners.pet.add.unknownType` | `POST /api/owners/11/pets` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 56 | `owners.pet.add.typeNoName` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 57 | `owners.pet.add.typeNameMismatch` | `POST /api/owners/11/pets` | 201 body | 201 body | MATCH |  |
| 58 | `owners.pet.add.longName` | `POST /api/owners/11/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 59 | `owners.pet.add.emptyName` | `POST /api/owners/11/pets` | 500 problem:ConstraintViolationException | 500 problem:ConstraintViolationException | MATCH |  |
| 60 | `owners.pet.add.typeIdAsString` | `POST /api/owners/11/pets` | 201 body | 201 body | MATCH |  |
| 61 | `owners.pet.update` | `PUT /api/owners/11/pets/14` | 204 | 204 | MATCH |  |
| 62 | `owners.pet.update.petMissing` | `PUT /api/owners/11/pets/999` | 404 | 404 | MATCH |  |
| 63 | `owners.pet.update.ownerMissing` | `PUT /api/owners/999/pets/14` | 404 | 404 | MATCH |  |
| 64 | `owners.pet.update.invalid` | `PUT /api/owners/11/pets/14` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 65 | `owners.pet.update.emptyName` | `PUT /api/owners/11/pets/14` | 500 problem:TransactionSystemException | 500 problem:TransactionSystemException | MATCH |  |
| 66 | `owners.pet.get.new` | `GET /api/owners/11/pets/14` | 200 body | 200 body | MATCH |  |
| 67 | `owners.visit.add` | `POST /api/owners/11/pets/14/visits` | 201 body | 201 body | MATCH |  |
| 68 | `owners.visit.add.later` | `POST /api/owners/11/pets/14/visits` | 201 body | 201 body | MATCH |  |
| 69 | `owners.visit.add.petMissing` | `POST /api/owners/11/pets/999/visits` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 70 | `owners.visit.add.noDate` | `POST /api/owners/11/pets/14/visits` | 404 problem:DataIntegrityViolationException | 201 body | DIFF | status, contentType, location, body |
| 71 | `owners.visit.add.invalid` | `POST /api/owners/11/pets/14/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 72 | `visits.add` | `POST /api/visits` | 201 body | 201 body | MATCH |  |
| 73 | `visits.add.missingPetId` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 74 | `visits.add.petMissing` | `POST /api/visits` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 75 | `visits.add.invalid` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 76 | `visits.update` | `PUT /api/visits/5` | 204 | 204 | MATCH |  |
| 77 | `visits.update.404` | `PUT /api/visits/999` | 404 | 404 | MATCH |  |
| 78 | `visits.update.invalid` | `PUT /api/visits/5` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 79 | `visits.get.afterUpdate` | `GET /api/visits/5` | 200 body | 200 body | MATCH |  |
| 80 | `pets.get.withVisits` | `GET /api/pets/14` | 200 body | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 81 | `pets.update` | `PUT /api/pets/14` | 204 | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 82 | `pets.update.minimal` | `PUT /api/pets/14` | 204 | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 83 | `pets.update.404` | `PUT /api/pets/999` | 404 | 404 | MATCH |  |
| 84 | `pets.update.invalid` | `PUT /api/pets/14` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 85 | `pets.update.emptyName` | `PUT /api/pets/14` | 500 problem:TransactionSystemException | 500 problem:TransactionSystemException | MATCH |  |
| 86 | `pets.get.afterUpdate` | `GET /api/pets/14` | 200 body | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 87 | `visits.delete` | `DELETE /api/visits/7` | 404 | 404 | MATCH |  |
| 88 | `visits.delete.404` | `DELETE /api/visits/999` | 404 | 404 | MATCH |  |
| 89 | `visits.list.afterWrites` | `GET /api/visits` | 200 [7] | 200 [8] | DIFF | body |
| 90 | `pettypes.add` | `POST /api/pettypes` | 201 body | 201 body | MATCH |  |
| 91 | `pettypes.add.invalid` | `POST /api/pettypes` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 92 | `pettypes.update` | `PUT /api/pettypes/7` | 204 | 204 | MATCH |  |
| 93 | `pettypes.update.noId` | `PUT /api/pettypes/7` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 94 | `pettypes.update.404` | `PUT /api/pettypes/999` | 404 | 404 | MATCH |  |
| 95 | `pettypes.update.invalid` | `PUT /api/pettypes/7` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 96 | `pettypes.list.afterWrites` | `GET /api/pettypes` | 200 [7] | 200 [7] | MATCH |  |
| 97 | `pettypes.delete` | `DELETE /api/pettypes/7` | 204 | 204 | MATCH |  |
| 98 | `pettypes.delete.404` | `DELETE /api/pettypes/999` | 404 | 404 | MATCH |  |
| 99 | `specialties.add` | `POST /api/specialties` | 201 body | 201 body | MATCH |  |
| 100 | `specialties.add.invalid` | `POST /api/specialties` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 101 | `specialties.update` | `PUT /api/specialties/4` | 204 | 204 | MATCH |  |
| 102 | `specialties.update.404` | `PUT /api/specialties/999` | 404 | 404 | MATCH |  |
| 103 | `specialties.update.invalid` | `PUT /api/specialties/4` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 104 | `specialties.get.afterUpdate` | `GET /api/specialties/4` | 200 body | 200 body | MATCH |  |
| 105 | `vets.add` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 106 | `vets.add.noSpecialties` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 107 | `vets.add.unknownSpecialty` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 108 | `vets.add.invalid` | `POST /api/vets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 109 | `vets.update` | `PUT /api/vets/7` | 204 | 204 | MATCH |  |
| 110 | `vets.update.404` | `PUT /api/vets/999` | 404 | 404 | MATCH |  |
| 111 | `vets.update.invalid` | `PUT /api/vets/7` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 112 | `vets.get.afterUpdate` | `GET /api/vets/7` | 200 body | 200 body | MATCH |  |
| 113 | `specialties.delete.inUse` | `DELETE /api/specialties/1` | 204 | 404 problem:DataIntegrityViolationException | DIFF | status, contentType, body |
| 114 | `vets.get.afterSpecialtyDelete` | `GET /api/vets/2` | 200 body | 200 body | DIFF | body |
| 115 | `specialties.delete.404` | `DELETE /api/specialties/999` | 404 | 404 | MATCH |  |
| 116 | `vets.delete` | `DELETE /api/vets/7` | 204 | 204 | MATCH |  |
| 117 | `vets.delete.404` | `DELETE /api/vets/999` | 404 | 404 | MATCH |  |
| 118 | `vets.list.afterWrites` | `GET /api/vets` | 200 [8] | 200 [8] | DIFF | body |
| 119 | `pets.delete` | `DELETE /api/pets/14` | 204 | 204 | MATCH |  |
| 120 | `pets.get.afterDelete` | `GET /api/pets/14` | 404 | 404 | MATCH |  |
| 121 | `pets.delete.404` | `DELETE /api/pets/999` | 404 | 404 | MATCH |  |
| 122 | `owners.delete` | `DELETE /api/owners/11` | 204 | 404 problem:DataIntegrityViolationException | DIFF | status, contentType, body |
| 123 | `owners.delete.withPets` | `DELETE /api/owners/6` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 124 | `visits.get.cascadeDeleted` | `GET /api/visits/1` | 200 body | 200 body | DIFF | body |
| 125 | `owners.delete.404` | `DELETE /api/owners/999` | 404 | 404 | MATCH |  |
| 126 | `pettypes.delete.inUse` | `DELETE /api/pettypes/4` | 204 | 204 | MATCH |  |
| 127 | `pets.get.cascadeDeletedByType` | `GET /api/pets/6` | 404 | 404 | MATCH |  |
| 128 | `owners.delete.exclusiveType` | `DELETE /api/owners/2` | 204 | 204 | MATCH |  |
| 129 | `pettypes.get.afterOwnerDelete` | `GET /api/pettypes/6` | 404 | 404 | MATCH |  |
| 130 | `owners.delete.sharedType` | `DELETE /api/owners/1` | 204 | 404 problem:DataIntegrityViolationException | DIFF | status, contentType, body |
| 131 | `pets.get.sameTypeOtherOwner` | `GET /api/pets/13` | 404 | 200 body | DIFF | status, contentType, body |
| 132 | `owners.list.afterDeletes` | `GET /api/owners` | 200 [10] | 200 [12] | DIFF | body |
| 133 | `users.add` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 134 | `users.add.prefixedRole` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 135 | `users.add.duplicate` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 136 | `users.add.noEnabled` | `POST /api/users` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 137 | `users.add.emptyRoleName` | `POST /api/users` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 138 | `users.add.noRoles` | `POST /api/users` | 500 problem:IllegalArgumentException | 500 problem:IllegalArgumentException | MATCH |  |
| 139 | `users.add.missingUsername` | `POST /api/users` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 140 | `auth.none` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 141 | `auth.wrongPassword` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 142 | `auth.admin.vets` | `GET /api/vets` | 200 [6] | 200 [8] | DIFF | body |
| 143 | `auth.admin.owners` | `GET /api/owners/1` | 200 body | 200 body | DIFF | body |
| 144 | `auth.admin.createOwnerOnlyUser` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 145 | `auth.ownerAdmin.owners` | `GET /api/owners/1` | 200 body | 200 body | DIFF | body |
| 146 | `auth.ownerAdmin.pettypes` | `GET /api/pettypes` | 200 [6] | 200 [4] | DIFF | body |
| 147 | `auth.ownerAdmin.vets.forbidden` | `GET /api/vets` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 148 | `auth.ownerAdmin.addPetType.forbidden` | `POST /api/pettypes` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 149 | `auth.ownerAdmin.addUser.forbidden` | `POST /api/users` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 150 | `auth.admin.createDisabledUser` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 151 | `auth.disabledUser` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 152 | `auth.admin.createPlainPasswordUser` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 153 | `auth.plainPasswordUser` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 154 | `auth.none.unknownRoute` | `GET /api/nope` | 401 | 401 | MATCH |  |
| 155 | `auth.none.health` | `GET /actuator/health` | 401 | 401 | MATCH |  |
| 156 | `auth.badBase64` | `GET /api/vets` | 401 | 401 | MATCH |  |
| 157 | `auth.lowercaseScheme` | `GET /api/vets` | 200 [6] | 200 [8] | DIFF | body |
| 158 | `auth.ownerAdmin.invalidBodyOnVetEndpoint` | `POST /api/vets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 159 | `auth.ownerAdmin.badIdOnVetEndpoint` | `GET /api/vets/abc` | 500 problem:MethodArgumentTypeMismatchException | 500 problem:MethodArgumentTypeMismatchException | MATCH |  |
| 160 | `auth.ownerAdmin.negativeIdOnVetEndpoint` | `GET /api/vets/-1` | 500 problem:AuthorizationDeniedException | 500 problem:AuthorizationDeniedException | MATCH |  |
| 161 | `health` | `GET /actuator/health` | 200 body | 200 body | MATCH |  |
| 162 | `health.noAccept` | `GET /actuator/health` | 200 body | 200 body | MATCH |  |
| 163 | `health.liveness` | `GET /actuator/health/liveness` | 200 body | 200 body | MATCH |  |
| 164 | `health.unknownGroup` | `GET /actuator/health/nope` | 404 | 404 | MATCH |  |
| 165 | `head.request` | `HEAD /api/pettypes` | 200 | 200 | MATCH |  |
| 166 | `options.plain` | `OPTIONS /api/pettypes` | 200 | 200 | MATCH |  |
| 167 | `owners.get.negativeId` | `GET /api/owners/-1` | 500 problem:ConstraintViolationException | 500 problem:ConstraintViolationException | MATCH |  |
| 168 | `owners.get.overflowId` | `GET /api/owners/99999999999` | 500 problem:MethodArgumentTypeMismatchException | 500 problem:MethodArgumentTypeMismatchException | MATCH |  |
| 169 | `owners.get.plusSign` | `GET /api/owners/+3` | 200 body | 200 body | DIFF | body |
| 170 | `owners.add.trailingGarbage` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 171 | `owners.add.nullBody` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 172 | `owners.add.arrayBody` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 173 | `owners.add.objectTelephone` | `POST /api/owners` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 174 | `owners.add.booleanTelephone` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 175 | `owners.add.floatTelephone` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 176 | `owners.add.uppercaseKey` | `POST /api/owners` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 177 | `owners.add.noContentType` | `POST /api/owners` | 500 problem:HttpMediaTypeNotSupportedException | 500 problem:HttpMediaTypeNotSupportedException | MATCH |  |
| 178 | `owners.add.charset` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 179 | `owners.add.unicodeName` | `POST /api/owners` | 201 body | 201 body | MATCH |  |
| 180 | `owners.pet.add.dateTime` | `POST /api/owners/3/pets` | 404 problem:DataIntegrityViolationException | 201 body | DIFF | status, contentType, location, body |
| 181 | `owners.pet.add.dateArray` | `POST /api/owners/3/pets` | 404 problem:DataIntegrityViolationException | 201 body | DIFF | status, contentType, location, body |
| 182 | `owners.pet.add.emptyDate` | `POST /api/owners/3/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 183 | `owners.pet.add.floatTypeId` | `POST /api/owners/3/pets` | 404 problem:DataIntegrityViolationException | 201 body | DIFF | status, contentType, location, body |
| 184 | `owners.pet.add.emptyTypeId` | `POST /api/owners/3/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 185 | `owners.pet.add.negativeTypeId` | `POST /api/owners/3/pets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 186 | `owners.pet.add.typeAsString` | `POST /api/owners/3/pets` | 500 problem:HttpMessageNotReadableException | 500 problem:HttpMessageNotReadableException | MATCH |  |
| 187 | `pets.update.invalidVisits` | `PUT /api/pets/3` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 188 | `pettypes.update.negativeId` | `PUT /api/pettypes/2` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 189 | `visits.add.negativePetId` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 190 | `visits.add.negativeId` | `POST /api/visits` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 191 | `visits.add.existingId` | `POST /api/visits` | 500 problem:ObjectOptimisticLockingFailureException | 201 body | DIFF | status, contentType, location, body |
| 192 | `visits.get.afterMerge` | `GET /api/visits/1` | 404 | 200 body | DIFF | status, contentType, body |
| 193 | `visits.add.existingIdMissingPet` | `POST /api/visits` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectRetrievalFailureException | DIFF | body |
| 194 | `visits.add.unknownId` | `POST /api/visits` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectOptimisticLockingFailureException | MATCH |  |
| 195 | `specialties.add.existingId` | `POST /api/specialties` | 201 body | 201 body | MATCH |  |
| 196 | `specialties.add.unknownId` | `POST /api/specialties` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectOptimisticLockingFailureException | MATCH |  |
| 197 | `specialties.add.negativeId` | `POST /api/specialties` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 198 | `vets.add.existingId` | `POST /api/vets` | 201 body | 201 body | MATCH |  |
| 199 | `vets.get.afterMerge` | `GET /api/vets/3` | 200 body | 200 body | MATCH |  |
| 200 | `vets.add.unknownId` | `POST /api/vets` | 500 problem:ObjectOptimisticLockingFailureException | 500 problem:ObjectOptimisticLockingFailureException | MATCH |  |
| 201 | `vets.add.missingSpecialties` | `POST /api/vets` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 202 | `vets.add.nullSpecialty` | `POST /api/vets` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 203 | `vets.update.specialtyNoName` | `PUT /api/vets/3` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 204 | `users.add.longUsername` | `POST /api/users` | 201 body | 404 problem:DataIntegrityViolationException | DIFF | status, contentType, body |
| 205 | `users.add.longRole` | `POST /api/users` | 201 body | 404 problem:DataIntegrityViolationException | DIFF | status, contentType, body |
| 206 | `users.add.emptyPassword` | `POST /api/users` | 400 problem:MethodArgumentNotValidException | 400 problem:MethodArgumentNotValidException | MATCH |  |
| 207 | `users.add.stringEnabled` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 208 | `users.add.intEnabled` | `POST /api/users` | 201 body | 201 body | MATCH |  |
| 209 | `users.add.nullRole` | `POST /api/users` | 500 problem:NullPointerException | 500 problem:NullPointerException | MATCH |  |
| 210 | `users.add.duplicateRoleInRequest` | `POST /api/users` | 404 problem:DataIntegrityViolationException | 404 problem:DataIntegrityViolationException | MATCH |  |
| 211 | `nullDate.visit.dated` | `POST /api/owners/3/pets/3/visits` | 404 problem:DataIntegrityViolationException | 201 body | DIFF | status, contentType, location, body |
| 212 | `nullDate.visit.undated` | `POST /api/owners/3/pets/3/visits` | 404 problem:DataIntegrityViolationException | 201 body | DIFF | status, contentType, location, body |
| 213 | `nullDate.owners.get` | `GET /api/owners/3` | 200 body | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 214 | `nullDate.owners.update` | `PUT /api/owners/3` | 204 | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 215 | `nullDate.owners.pet.get` | `GET /api/owners/3/pets/3` | 404 | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 216 | `nullDate.owners.pet.update` | `PUT /api/owners/3/pets/3` | 404 | 204 | DIFF | status |
| 217 | `nullDate.pets.update` | `PUT /api/pets/3` | 404 | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 218 | `nullDate.owners.list` | `GET /api/owners` | 200 [12] | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 219 | `nullDate.pets.list` | `GET /api/pets` | 200 [2] | 500 problem:NullPointerException | DIFF | status, contentType, body |
| 220 | `nullDate.visits.list` | `GET /api/visits` | 404 | 200 [6] | DIFF | status, contentType, body |

**171/220 cases identical** (status, content type, Location, WWW-Authenticate, CORS and security headers, normalised JSON body).
