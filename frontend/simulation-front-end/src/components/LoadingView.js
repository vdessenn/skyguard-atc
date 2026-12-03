// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Jean-Daniel Boutin, Victor Dessenne, Maksen Ghrous, Paul Wacquet

import { TailSpin } from 'react-loader-spinner'

export default function LoadingView() {
  return (
    <div>
    <div className="centered-div">
      <TailSpin visible={true} color="black" />
      <span>Chargement des données de vol...</span>
    </div>
    </div>
    )
}