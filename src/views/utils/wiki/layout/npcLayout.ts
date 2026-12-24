export function npcFields(parts: string[]) {
  const type = parts.indexOf('NPC')
  if (type < 0 || type > 1) return
  const english = parts[type + 1] === 'Information'
  if (!english && parts[type + 1] !== 'Informações') return
  const location = type + 2
  if (parts[location] !== (english ? 'Location' : 'Localização')) return
  const role = parts.indexOf(english ? 'Role' : 'Função', location + 1)
  const voice = parts.indexOf(english ? 'Voiced By' : 'Voz de', role + 1)
  if (role <= location || voice <= role) return
  return { type, location, role, voice }
}

export function npcIntro(value: string) {
  return value
    .replace('Próximo Regente Justo de ', 'Pretendente ao governo de ')
    .replace(
      ' afirma ser o próximo governante de Limgrave, você vai encontrá-lo enquanto você faz o seu caminho para baixo as bordas em ',
      ' afirma ser o legítimo sucessor ao governo de Limgrave. Você o encontra ao descer pelas saliências rochosas de ',
    )
    .replace(' vai pedir a sua ajuda para limpar e limpar ', ' pede sua ajuda para retomar o ')
    .replace(
      ' que está sendo atualmente invadida por diferentes inimigos.',
      ', ocupado por inimigos.',
    )
}
