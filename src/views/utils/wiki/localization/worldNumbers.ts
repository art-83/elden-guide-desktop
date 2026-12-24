export function worldNumbers(section: string, value: string): string {
  if (section === 'p23810-s4') {
    return value.replace(
      '1Nós, na realidade, somos a coleção de 1013 células.',
      '1. Nosso corpo contém cerca de 10¹³ células.',
    ).replaceAll('(H20)', '(H₂O)')
  }
  if (section === 'p26530-s2') {
    return value.replace(
      ' acordos (0.07% Max HP) + 7 por segundo durante 90 segundos.',
      ' causa dano de (0,07% dos PV máximos) + 7 por segundo durante 90 segundos.',
    ).replace(
      '6.3% Max HP + 630 danos durante toda a sua duração.',
      'O dano total é de 6,3% dos PV máximos + 630.',
    )
  }
  return value
}
