// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 Jean-Daniel Boutin, Victor Dessenne, Maksen Ghrous, Paul Wacquet

import { CircleMarker, Polyline } from 'react-leaflet'


export default function RouteView({route}) {
    return (
        <div>
            {
                route.map(tag =>
                    <CircleMarker center={tag} pathOptions={{ color: "orange" }} radius={2}/>
                )
            }
            <Polyline pathOptions={{ color: "orange" }} positions={route} />
        </div>
    )
}
